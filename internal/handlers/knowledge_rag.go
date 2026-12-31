package handlers

import (
	"context"
	"fmt"
	"html"
	"io"
	"math"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

// RAGMatch represents a single retrieved knowledge chunk ranked by hybrid vector + keyword relevance.
type RAGMatch struct {
	DocumentID    uuid.UUID `json:"document_id"`
	DocumentTitle string    `json:"document_title"`
	ChunkIndex    int       `json:"chunk_index"`
	Content       string    `json:"content"`
	Score         float64   `json:"score"`
}

var (
	scriptStyleRe = regexp.MustCompile(`(?is)<(script|style|noscript)[^>]*>.*?</(script|style|noscript)>`)
	multiSpaceRe  = regexp.MustCompile(`\s+`)
	wordTokenRe   = regexp.MustCompile(`[a-z0-9]{2,}`)
	pdfAsciiRe    = regexp.MustCompile(`[A-Za-z0-9][A-Za-z0-9 ,.:;₹$%\-/()'"!?]{6,}`)
	sitemapLocRe  = regexp.MustCompile(`(?is)<loc>\s*([^<\s]+)\s*</loc>`)
	hrefLinkRe    = regexp.MustCompile(`(?i)href=["']([^"'#]+)["']`)
)

func isSkippableCrawlURL(raw string) bool {
	lower := strings.ToLower(raw)
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico", ".css", ".js", ".woff", ".woff2", ".ttf", ".zip", ".mp4", ".mp3", ".xml", ".json"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	for _, skip := range []string{"/wp-json", "/wp-admin", "/cdn-cgi", "mailto:", "tel:", "javascript:"} {
		if strings.Contains(lower, skip) {
			return true
		}
	}
	return false
}

func pagePriorityScore(u string) int {
	lower := strings.ToLower(u)
	keywords := []string{"pricing", "price", "plan", "service", "product", "course", "about", "faq", "contact", "feature", "policy", "refund", "shipping", "catalog", "menu"}
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return 2
		}
	}
	return 1
}

// fetchPageAsMarkdown fetches a page directly first (fast for Next.js/WordPress/SSR),
// and falls back to Jina Reader (r.jina.ai) if the page is a pure JS SPA with little static text.
func (a *App) fetchPageAsMarkdown(ctx context.Context, pageURL string) string {
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// 1. Fast direct SSRF-safe HTTP fetch with standard browser User-Agent
	var directText string
	if dReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, pageURL, nil); err == nil {
		dReq.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NexWhatBot/1.0; +https://nexwhat.nexteir.in)")
		dReq.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain")
		if resp, err := a.HTTPClient.Do(dReq); err == nil {
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
				cleaned := scriptStyleRe.ReplaceAllString(string(bodyBytes), " ")
				cleaned = htmlTagRe.ReplaceAllString(cleaned, " ")
				cleaned = html.UnescapeString(cleaned)
				directText = strings.TrimSpace(multiSpaceRe.ReplaceAllString(cleaned, " "))
			}
			resp.Body.Close()
		}
	}
	if len(directText) >= 250 {
		return directText
	}

	// 2. Fallback: Jina Reader (r.jina.ai) for client-side rendered React/Vue SPAs
	jinaURL := "https://r.jina.ai/" + pageURL
	if jReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, jinaURL, nil); err == nil {
		jReq.Header.Set("Accept", "text/markdown")
		jReq.Header.Set("X-Return-Format", "markdown")
		jReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
		client := &http.Client{Timeout: 10 * time.Second}
		if resp, err := client.Do(jReq); err == nil {
			defer resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
				md := strings.TrimSpace(string(bodyBytes))
				if len(md) >= 80 {
					return md
				}
			}
		}
	}

	return directText
}

// discoverSitePages finds up to maxPages same-domain URLs via sitemap.xml and homepage links.
func (a *App) discoverSitePages(ctx context.Context, startURL string, maxPages int) []string {
	parsed, err := url.Parse(startURL)
	if err != nil || parsed.Host == "" {
		return []string{startURL}
	}
	if maxPages <= 1 {
		return []string{startURL}
	}

	seen := map[string]bool{startURL: true}
	candidates := []string{}

	addCandidate := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" || isSkippableCrawlURL(raw) {
			return
		}
		u, err := parsed.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			return
		}
		if !strings.EqualFold(u.Host, parsed.Host) {
			return
		}
		u.Fragment = ""
		norm := strings.TrimRight(u.String(), "/")
		if norm == "" || seen[norm] || seen[norm+"/"] {
			return
		}
		seen[norm] = true
		candidates = append(candidates, norm)
	}

	// 1. Check /sitemap.xml (including sitemapindex sub-sitemaps)
	smCtx, smCancel := context.WithTimeout(ctx, 8*time.Second)
	sitemapURL := fmt.Sprintf("%s://%s/sitemap.xml", parsed.Scheme, parsed.Host)
	if sReq, err := http.NewRequestWithContext(smCtx, http.MethodGet, sitemapURL, nil); err == nil {
		sReq.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NexWhatBot/1.0; +https://nexwhat.nexteir.in)")
		if resp, err := a.HTTPClient.Do(sReq); err == nil {
			if resp.StatusCode == 200 {
				b, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
				smBody := string(b)
				var subSitemaps []string
				for _, m := range sitemapLocRe.FindAllStringSubmatch(smBody, 200) {
					if len(m) > 1 {
						loc := strings.TrimSpace(m[1])
						if strings.HasSuffix(strings.ToLower(loc), ".xml") && len(subSitemaps) < 3 {
							subSitemaps = append(subSitemaps, loc)
						} else {
							addCandidate(loc)
						}
					}
				}
				for _, subURL := range subSitemaps {
					if subReq, err := http.NewRequestWithContext(smCtx, http.MethodGet, subURL, nil); err == nil {
						subReq.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NexWhatBot/1.0; +https://nexwhat.nexteir.in)")
						if subResp, err := a.HTTPClient.Do(subReq); err == nil {
							if subResp.StatusCode == 200 {
								sb, _ := io.ReadAll(io.LimitReader(subResp.Body, 512*1024))
								for _, m := range sitemapLocRe.FindAllStringSubmatch(string(sb), 200) {
									if len(m) > 1 {
										addCandidate(m[1])
									}
								}
							}
							subResp.Body.Close()
						}
					}
				}
			}
			resp.Body.Close()
		}
	}
	smCancel()

	// 2. Scan homepage internal links
	hpCtx, hpCancel := context.WithTimeout(ctx, 6*time.Second)
	if hReq, err := http.NewRequestWithContext(hpCtx, http.MethodGet, startURL, nil); err == nil {
		hReq.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NexWhatBot/1.0; +https://nexwhat.nexteir.in)")
		if resp, err := a.HTTPClient.Do(hReq); err == nil {
			if resp.StatusCode == 200 {
				b, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
				for _, m := range hrefLinkRe.FindAllStringSubmatch(string(b), 250) {
					if len(m) > 1 {
						addCandidate(m[1])
					}
				}
			}
			resp.Body.Close()
		}
	}
	hpCancel()

	// 3. Depth-2 discovery: if fewer than maxPages found so far, scan top 4 discovered pages for deeper links
	if len(candidates)+1 < maxPages && len(candidates) > 0 {
		depthLimit := len(candidates)
		if depthLimit > 4 {
			depthLimit = 4
		}
		var dWG sync.WaitGroup
		var dMu sync.Mutex
		for i := 0; i < depthLimit; i++ {
			target := candidates[i]
			dWG.Add(1)
			go func(uStr string) {
				defer dWG.Done()
				dCtx, dCancel := context.WithTimeout(ctx, 5*time.Second)
				defer dCancel()
				if dReq, err := http.NewRequestWithContext(dCtx, http.MethodGet, uStr, nil); err == nil {
					dReq.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NexWhatBot/1.0; +https://nexwhat.nexteir.in)")
					if resp, err := a.HTTPClient.Do(dReq); err == nil {
						if resp.StatusCode == 200 {
							b, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
							matches := hrefLinkRe.FindAllStringSubmatch(string(b), 150)
							dMu.Lock()
							for _, m := range matches {
								if len(m) > 1 {
									addCandidate(m[1])
								}
							}
							dMu.Unlock()
						}
						resp.Body.Close()
					}
				}
			}(target)
		}
		dWG.Wait()
	}

	// Sort candidates so key business pages (pricing, services, about, faq, contact) come first
	sort.SliceStable(candidates, func(i, j int) bool {
		return pagePriorityScore(candidates[i]) > pagePriorityScore(candidates[j])
	})

	result := []string{startURL}
	for _, c := range candidates {
		if len(result) >= maxPages {
			break
		}
		result = append(result, c)
	}
	return result
}

func chunkDocumentText(text string, chunkSize, overlap int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if chunkSize <= 0 {
		chunkSize = 750
	}
	if overlap < 0 || overlap >= chunkSize {
		overlap = 100
	}

	// Normalize excessive blank lines while preserving paragraph breaks
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var cleanedLines []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l != "" {
			cleanedLines = append(cleanedLines, l)
		}
	}
	full := strings.Join(cleanedLines, "\n")
	runes := []rune(full)
	if len(runes) <= chunkSize {
		return []string{full}
	}

	var chunks []string
	step := chunkSize - overlap
	for start := 0; start < len(runes); start += step {
		end := start + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		chunk := strings.TrimSpace(string(runes[start:end]))
		if len(chunk) >= 20 {
			chunks = append(chunks, chunk)
		}
		if end == len(runes) {
			break
		}
	}
	return chunks
}

func cosineSimilarity(a, b []float64) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func keywordOverlapScore(query, content string) float64 {
	qTokens := wordTokenRe.FindAllString(strings.ToLower(query), -1)
	if len(qTokens) == 0 {
		return 0
	}
	cLower := strings.ToLower(content)
	seen := map[string]bool{}
	hits := 0
	unique := 0
	for _, tok := range qTokens {
		if seen[tok] {
			continue
		}
		seen[tok] = true
		unique++
		if strings.Contains(cLower, tok) {
			hits++
		}
	}
	if unique == 0 {
		return 0
	}
	return float64(hits) / float64(unique)
}

func fallbackExtractPDFText(pdfBytes []byte) string {
	// Lightweight ASCII text extraction fallback when Vertex AI PDF extraction is unavailable
	matches := pdfAsciiRe.FindAllString(string(pdfBytes), 400)
	var out []string
	for _, m := range matches {
		m = strings.TrimSpace(m)
		if strings.Contains(m, "endobj") || strings.Contains(m, "endstream") || strings.HasPrefix(m, "PDF-") {
			continue
		}
		out = append(out, m)
	}
	return strings.Join(out, "\n")
}

// indexDocumentChunks splits extracted text into overlapping chunks, embeds via Vertex AI, and saves to Postgres.
func (a *App) indexDocumentChunks(ctx context.Context, doc *models.KnowledgeDocument, extractedText string) error {
	chunks := chunkDocumentText(extractedText, 900, 120)
	if len(chunks) == 0 {
		return fmt.Errorf("no readable text could be extracted from this source")
	}
	// Cap at 150 chunks per document (~135 KB of clean text covering full multi-page sites)
	if len(chunks) > 150 {
		chunks = chunks[:150]
	}

	preview := extractedText
	if len(preview) > 280 {
		preview = preview[:277] + "..."
	}

	// Embed chunks concurrently (10 workers) so full-site Vertex AI embedding finishes quickly
	records := make([]models.KnowledgeChunk, len(chunks))
	sem := make(chan struct{}, 10)
	var wg sync.WaitGroup
	for i, text := range chunks {
		wg.Add(1)
		go func(idx int, body string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			var vec []float64
			embCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
			if emb, err := a.embedTextVertexAI(embCtx, body); err == nil {
				vec = emb
			}
			cancel()

			records[idx] = models.KnowledgeChunk{
				OrganizationID: doc.OrganizationID,
				DocumentID:     doc.ID,
				DocumentTitle:  doc.Title,
				ChunkIndex:     idx,
				Content:        body,
				Embedding:      models.Float64Array(vec),
				TokenCount:     len(strings.Fields(body)),
			}
		}(i, text)
	}
	wg.Wait()

	if err := a.DB.Create(&records).Error; err != nil {
		return err
	}

	doc.ChunkCount = len(records)
	doc.Status = "indexed"
	doc.RawPreview = preview
	doc.ErrorMessage = ""
	return a.DB.Save(doc).Error
}

// retrieveOrgRAGContext performs per-business hybrid Vector (cosine) + Keyword RAG retrieval.
func (a *App) retrieveOrgRAGContext(ctx context.Context, orgID uuid.UUID, query string, topK int) []RAGMatch {
	if orgID == uuid.Nil || strings.TrimSpace(query) == "" {
		return nil
	}
	if topK <= 0 {
		topK = 5
	}

	var chunks []models.KnowledgeChunk
	if err := a.DB.Where("organization_id = ?", orgID).Limit(1500).Find(&chunks).Error; err != nil || len(chunks) == 0 {
		return nil
	}

	var queryVec []float64
	if emb, err := a.embedTextVertexAI(ctx, query); err == nil {
		queryVec = emb
	}

	matches := make([]RAGMatch, 0, len(chunks))
	for _, ch := range chunks {
		kwScore := keywordOverlapScore(query, ch.Content)
		vecScore := 0.0
		if len(queryVec) > 0 && len(ch.Embedding) == len(queryVec) {
			vecScore = cosineSimilarity(queryVec, []float64(ch.Embedding))
		}

		var finalScore float64
		if vecScore > 0 {
			finalScore = 0.75*vecScore + 0.25*kwScore
		} else {
			finalScore = kwScore
		}

		if finalScore >= 0.15 {
			matches = append(matches, RAGMatch{
				DocumentID:    ch.DocumentID,
				DocumentTitle: ch.DocumentTitle,
				ChunkIndex:    ch.ChunkIndex,
				Content:       ch.Content,
				Score:         math.Round(finalScore*1000) / 1000,
			})
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Score > matches[j].Score
	})

	if len(matches) > topK {
		matches = matches[:topK]
	}
	return matches
}

// ListKnowledgeDocuments returns all RAG knowledge documents uploaded by the current organization.
func (a *App) ListKnowledgeDocuments(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Organization context required", nil, "")
	}

	var docs []models.KnowledgeDocument
	if err := a.DB.Where("organization_id = ?", orgID).Order("created_at DESC").Find(&docs).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to load knowledge documents", nil, "")
	}

	var totalChunks int64
	a.DB.Model(&models.KnowledgeChunk{}).Where("organization_id = ?", orgID).Count(&totalChunks)

	return r.SendEnvelope(map[string]any{
		"documents":    docs,
		"total_chunks": totalChunks,
	})
}

// UploadKnowledgeDocument ingests a business PDF, TXT, MD, or CSV file into the per-business Vector RAG store.
func (a *App) UploadKnowledgeDocument(r *fastglue.Request) error {
	orgID, userID, err := a.getOrgAndUserID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Organization context required", nil, "")
	}

	fileHeader, err := r.RequestCtx.FormFile("file")
	if err != nil || fileHeader == nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "File is required (multipart field 'file')", nil, "")
	}
	if fileHeader.Size > 15*1024*1024 {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "File exceeds maximum size of 15 MB", nil, "")
	}

	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(fileHeader.Filename), "."))
	switch ext {
	case "pdf", "txt", "md", "csv":
	default:
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Unsupported file type. Please upload PDF, TXT, MD, or CSV.", nil, "")
	}

	f, err := fileHeader.Open()
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to read uploaded file", nil, "")
	}
	defer f.Close()

	fileBytes, err := io.ReadAll(f)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to read file bytes", nil, "")
	}

	title := strings.TrimSpace(string(r.RequestCtx.FormValue("title")))
	if title == "" {
		title = strings.TrimSuffix(fileHeader.Filename, filepath.Ext(fileHeader.Filename))
	}

	var createdBy *uuid.UUID
	if userID != uuid.Nil {
		createdBy = &userID
	}

	doc := models.KnowledgeDocument{
		OrganizationID: orgID,
		Title:          title,
		SourceType:     ext,
		FileName:       fileHeader.Filename,
		FileSize:       fileHeader.Size,
		Status:         "processing",
		CreatedByID:    createdBy,
	}
	if err := a.DB.Create(&doc).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to create knowledge document record", nil, "")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	var extractedText string
	if ext == "pdf" {
		extractedText, err = a.extractPDFTextWithVertexAI(ctx, fileBytes)
		if err != nil || strings.TrimSpace(extractedText) == "" {
			a.Log.Warn("Vertex AI PDF extraction fallback used", "error", err, "file", fileHeader.Filename)
			extractedText = fallbackExtractPDFText(fileBytes)
		}
	} else {
		if !utf8.Valid(fileBytes) {
			extractedText = strings.ToValidUTF8(string(fileBytes), "")
		} else {
			extractedText = string(fileBytes)
		}
	}

	if err := a.indexDocumentChunks(ctx, &doc, extractedText); err != nil {
		doc.Status = "failed"
		doc.ErrorMessage = err.Error()
		_ = a.DB.Save(&doc)
		return r.SendErrorEnvelope(fasthttp.StatusUnprocessableEntity, "Failed to index document: "+err.Error(), doc, "")
	}

	return r.SendEnvelope(doc)
}

// AddKnowledgeSource ingests a Website URL or raw Q&A / policy text into the per-business Vector RAG store.
func (a *App) AddKnowledgeSource(r *fastglue.Request) error {
	orgID, userID, err := a.getOrgAndUserID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Organization context required", nil, "")
	}

	var req struct {
		Title      string `json:"title"`
		SourceType string `json:"source_type"` // url or text
		SourceURL  string `json:"source_url"`
		Content    string `json:"content"`
		MaxPages   int    `json:"max_pages"` // for website multi-page crawling (1..15)
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	sourceType := strings.ToLower(strings.TrimSpace(req.SourceType))
	if sourceType == "" {
		if strings.TrimSpace(req.SourceURL) != "" {
			sourceType = "url"
		} else {
			sourceType = "text"
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	var extractedText string
	title := strings.TrimSpace(req.Title)

	if sourceType == "url" {
		rawURL := strings.TrimSpace(req.SourceURL)
		if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Valid http:// or https:// URL is required", nil, "")
		}
		if title == "" {
			title = rawURL
		}
		maxPages := req.MaxPages
		if maxPages <= 0 {
			maxPages = 25
		}
		if maxPages > 30 {
			maxPages = 30
		}

		pages := a.discoverSitePages(ctx, rawURL, maxPages)
		pageTexts := make([]string, len(pages))
		var crawlWG sync.WaitGroup
		crawlSem := make(chan struct{}, 6)
		for i, pURL := range pages {
			crawlWG.Add(1)
			go func(idx int, target string) {
				defer crawlWG.Done()
				crawlSem <- struct{}{}
				defer func() { <-crawlSem }()
				md := a.fetchPageAsMarkdown(ctx, target)
				if len(md) >= 50 {
					pageTexts[idx] = fmt.Sprintf("## Source Page: %s\n%s", target, md)
				}
			}(i, pURL)
		}
		crawlWG.Wait()

		var sections []string
		for _, s := range pageTexts {
			if s != "" {
				sections = append(sections, s)
			}
		}
		extractedText = strings.Join(sections, "\n\n---\n\n")
		if strings.TrimSpace(extractedText) == "" {
			return r.SendErrorEnvelope(fasthttp.StatusBadGateway, "Could not extract readable content from this website URL", nil, "")
		}
	} else {
		extractedText = strings.TrimSpace(req.Content)
		if extractedText == "" {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Knowledge text content is required", nil, "")
		}
		if title == "" {
			title = "Business Knowledge Note"
		}
	}

	var createdBy *uuid.UUID
	if userID != uuid.Nil {
		createdBy = &userID
	}

	doc := models.KnowledgeDocument{
		OrganizationID: orgID,
		Title:          title,
		SourceType:     sourceType,
		SourceURL:      strings.TrimSpace(req.SourceURL),
		FileSize:       int64(len(extractedText)),
		Status:         "processing",
		CreatedByID:    createdBy,
	}
	if err := a.DB.Create(&doc).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to create knowledge document", nil, "")
	}

	if err := a.indexDocumentChunks(ctx, &doc, extractedText); err != nil {
		doc.Status = "failed"
		doc.ErrorMessage = err.Error()
		_ = a.DB.Save(&doc)
		return r.SendErrorEnvelope(fasthttp.StatusUnprocessableEntity, "Failed to index knowledge: "+err.Error(), doc, "")
	}

	return r.SendEnvelope(doc)
}

// DeleteKnowledgeDocument deletes a document and all of its Vector RAG chunks for the current organization.
func (a *App) DeleteKnowledgeDocument(r *fastglue.Request) error {
	orgID, orgErr := a.getOrgID(r)
	docID, err := uuid.Parse(r.RequestCtx.UserValue("id").(string))
	if err != nil || orgErr != nil || orgID == uuid.Nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Invalid document ID", nil, "")
	}

	a.DB.Where("organization_id = ? AND document_id = ?", orgID, docID).Delete(&models.KnowledgeChunk{})
	res := a.DB.Where("organization_id = ? AND id = ?", orgID, docID).Delete(&models.KnowledgeDocument{})
	if res.Error != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to delete document", nil, "")
	}

	return r.SendEnvelope(map[string]any{"deleted": true})
}

// SearchKnowledgeRAG lets a business test what chunks the Vector RAG engine retrieves for any customer question.
func (a *App) SearchKnowledgeRAG(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Organization context required", nil, "")
	}

	var req struct {
		Query string `json:"query"`
		TopK  int    `json:"top_k"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}
	if strings.TrimSpace(req.Query) == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Query is required", nil, "")
	}
	if req.TopK <= 0 || req.TopK > 10 {
		req.TopK = 5
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	matches := a.retrieveOrgRAGContext(ctx, orgID, req.Query, req.TopK)
	return r.SendEnvelope(map[string]any{
		"query":   req.Query,
		"matches": matches,
	})
}
