package handlers

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

// ListEcommerceHub returns products, orders, connected commerce/payment connectors, and KPI stats for the org.
func (a *App) ListEcommerceHub(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	var products []models.CatalogProduct
	_ = a.DB.Where("organization_id = ?", orgID).Order("created_at desc").Limit(250).Find(&products)

	var orders []models.CommerceOrder
	_ = a.DB.Where("organization_id = ?", orgID).Order("created_at desc").Limit(200).Find(&orders)

	var integrations []models.OrgIntegration
	_ = a.DB.Where("organization_id = ? AND category IN ? AND is_enabled = true", orgID, []string{"ecommerce", "payments"}).Find(&integrations)

	connectedProviders := map[string]bool{}
	for _, integ := range integrations {
		connectedProviders[integ.Provider] = true
	}

	var totalRevenue int64
	var paidOrders int
	var pendingPayment int
	for _, o := range orders {
		if o.PaymentStatus == "paid" {
			paidOrders++
			totalRevenue += o.Subtotal
		} else if o.PaymentStatus == "pending" || o.PaymentStatus == "link_sent" {
			pendingPayment++
		}
	}

	return r.SendEnvelope(map[string]any{
		"products":            products,
		"orders":              orders,
		"connected_providers": connectedProviders,
		"stats": map[string]any{
			"total_products":  len(products),
			"total_orders":    len(orders),
			"paid_orders":     paidOrders,
			"pending_payment": pendingPayment,
			"total_revenue":   totalRevenue,
		},
	})
}

// CreateEcommerceProduct creates a product directly in the organization's default E-Commerce Hub catalog.
func (a *App) CreateEcommerceProduct(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	var req struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		PriceMajor  float64 `json:"price"` // e.g. 1499.00 (stored as paise/cents = 149900)
		Currency    string  `json:"currency"`
		ImageURL    string  `json:"image_url"`
		URL         string  `json:"url"`
		SKU         string  `json:"sku"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}
	if strings.TrimSpace(req.Name) == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Product name is required", nil, "")
	}

	catalog := a.ensureDefaultOrgCatalog(orgID)
	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "INR"
	}
	sku := strings.TrimSpace(req.SKU)
	if sku == "" {
		sku = "SKU-" + strings.ToUpper(uuid.New().String()[:8])
	}

	prod := models.CatalogProduct{
		OrganizationID: orgID,
		CatalogID:      catalog.ID,
		MetaProductID:  "local-" + uuid.New().String()[:12],
		Name:           strings.TrimSpace(req.Name),
		Description:    strings.TrimSpace(req.Description),
		Price:          int64(math.Round(req.PriceMajor * 100)),
		Currency:       currency,
		URL:            strings.TrimSpace(req.URL),
		ImageURL:       strings.TrimSpace(req.ImageURL),
		RetailerID:     sku,
		IsActive:       true,
	}
	if err := a.DB.Create(&prod).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to create product", nil, "")
	}
	return r.SendEnvelope(map[string]any{"product": prod})
}

// DeleteEcommerceProduct removes a product from the organization's E-Commerce Hub.
func (a *App) DeleteEcommerceProduct(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	id, err := parsePathUUID(r, "id", "product")
	if err != nil {
		return nil
	}
	_ = a.DB.Where("id = ? AND organization_id = ?", id, orgID).Delete(&models.CatalogProduct{})
	return r.SendEnvelope(map[string]string{"message": "Product deleted"})
}

// SyncEcommerceProducts imports products from the organization's connected Shopify or WooCommerce store.
func (a *App) SyncEcommerceProducts(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	var integrations []models.OrgIntegration
	_ = a.DB.Where("organization_id = ? AND category = 'ecommerce' AND is_enabled = true", orgID).Find(&integrations)
	if len(integrations) == 0 {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Connect Shopify or WooCommerce in Integrations first to sync products", nil, "")
	}

	catalog := a.ensureDefaultOrgCatalog(orgID)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	synced := 0
	var lastErr string

	for _, integ := range integrations {
		switch integ.Provider {
		case "shopify":
			n, err := a.syncShopifyStoreProducts(ctx, orgID, catalog.ID, integ.Config)
			if err != nil {
				lastErr = "Shopify: " + err.Error()
			} else {
				synced += n
			}
		case "woocommerce":
			n, err := a.syncWooCommerceStoreProducts(ctx, orgID, catalog.ID, integ.Config)
			if err != nil {
				lastErr = "WooCommerce: " + err.Error()
			} else {
				synced += n
			}
		}
	}

	if synced == 0 && lastErr != "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Sync failed: "+lastErr, nil, "")
	}
	return r.SendEnvelope(map[string]any{
		"synced_count": synced,
		"message":      fmt.Sprintf("Synced %d products into E-Commerce Hub", synced),
	})
}

func (a *App) ensureDefaultOrgCatalog(orgID uuid.UUID) models.Catalog {
	var cat models.Catalog
	if err := a.DB.Where("organization_id = ?", orgID).Order("created_at asc").First(&cat).Error; err == nil {
		return cat
	}
	cat = models.Catalog{
		OrganizationID: orgID,
		MetaCatalogID:  "nexwhat-hub-" + orgID.String()[:8],
		Name:           "E-Commerce Hub Catalog",
		IsActive:       true,
	}
	_ = a.DB.Create(&cat)
	return cat
}

func (a *App) syncShopifyStoreProducts(ctx context.Context, orgID, catalogID uuid.UUID, cfg models.JSONB) (int, error) {
	domain := strings.TrimPrefix(strings.TrimPrefix(jsonbStr(cfg, "store_domain"), "https://"), "http://")
	domain = strings.TrimSuffix(domain, "/")
	token := jsonbStr(cfg, "access_token")
	if domain == "" || token == "" {
		return 0, fmt.Errorf("store_domain and access_token are required")
	}

	endpoint := fmt.Sprintf("https://%s/admin/api/2024-10/products.json?limit=50", domain)
	req, _ := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	req.Header.Set("X-Shopify-Access-Token", token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	var out struct {
		Products []struct {
			ID       int64  `json:"id"`
			Title    string `json:"title"`
			BodyHTML string `json:"body_html"`
			Handle   string `json:"handle"`
			Variants []struct {
				Price string `json:"price"`
				SKU   string `json:"sku"`
			} `json:"variants"`
			Image struct {
				Src string `json:"src"`
			} `json:"image"`
		} `json:"products"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return 0, err
	}

	count := 0
	for _, p := range out.Products {
		priceCents := int64(0)
		sku := fmt.Sprintf("SHP-%d", p.ID)
		if len(p.Variants) > 0 {
			if f, err := strconv.ParseFloat(p.Variants[0].Price, 64); err == nil {
				priceCents = int64(math.Round(f * 100))
			}
			if strings.TrimSpace(p.Variants[0].SKU) != "" {
				sku = strings.TrimSpace(p.Variants[0].SKU)
			}
		}
		metaID := fmt.Sprintf("shopify-%s-%d", orgID.String()[:8], p.ID)
		var existing models.CatalogProduct
		err := a.DB.Where("organization_id = ? AND meta_product_id = ?", orgID, metaID).First(&existing).Error
		if err != nil {
			_ = a.DB.Create(&models.CatalogProduct{
				OrganizationID: orgID,
				CatalogID:      catalogID,
				MetaProductID:  metaID,
				Name:           p.Title,
				Description:    stripHTMLTagsSimple(p.BodyHTML),
				Price:          priceCents,
				Currency:       "INR",
				URL:            fmt.Sprintf("https://%s/products/%s", domain, p.Handle),
				ImageURL:       p.Image.Src,
				RetailerID:     sku,
				IsActive:       true,
			})
		} else {
			_ = a.DB.Model(&existing).Updates(map[string]any{
				"name":        p.Title,
				"description": stripHTMLTagsSimple(p.BodyHTML),
				"price":       priceCents,
				"image_url":   p.Image.Src,
				"retailer_id": sku,
			})
		}
		count++
	}
	return count, nil
}

func (a *App) syncWooCommerceStoreProducts(ctx context.Context, orgID, catalogID uuid.UUID, cfg models.JSONB) (int, error) {
	storeURL := strings.TrimSuffix(jsonbStr(cfg, "store_url"), "/")
	ck := jsonbStr(cfg, "consumer_key")
	cs := jsonbStr(cfg, "consumer_secret")
	if storeURL == "" || ck == "" || cs == "" {
		return 0, fmt.Errorf("store_url, consumer_key, and consumer_secret are required")
	}

	endpoint := fmt.Sprintf("%s/wp-json/wc/v3/products?per_page=50&consumer_key=%s&consumer_secret=%s", storeURL, url.QueryEscape(ck), url.QueryEscape(cs))
	req, _ := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	var items []struct {
		ID               int64  `json:"id"`
		Name             string `json:"name"`
		ShortDescription string `json:"short_description"`
		Price            string `json:"price"`
		SKU              string `json:"sku"`
		Permalink        string `json:"permalink"`
		Images           []struct {
			Src string `json:"src"`
		} `json:"images"`
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return 0, err
	}

	count := 0
	for _, p := range items {
		priceCents := int64(0)
		if f, err := strconv.ParseFloat(p.Price, 64); err == nil {
			priceCents = int64(math.Round(f * 100))
		}
		img := ""
		if len(p.Images) > 0 {
			img = p.Images[0].Src
		}
		sku := strings.TrimSpace(p.SKU)
		if sku == "" {
			sku = fmt.Sprintf("WOO-%d", p.ID)
		}
		metaID := fmt.Sprintf("woo-%s-%d", orgID.String()[:8], p.ID)
		var existing models.CatalogProduct
		err := a.DB.Where("organization_id = ? AND meta_product_id = ?", orgID, metaID).First(&existing).Error
		if err != nil {
			_ = a.DB.Create(&models.CatalogProduct{
				OrganizationID: orgID,
				CatalogID:      catalogID,
				MetaProductID:  metaID,
				Name:           p.Name,
				Description:    stripHTMLTagsSimple(p.ShortDescription),
				Price:          priceCents,
				Currency:       "INR",
				URL:            p.Permalink,
				ImageURL:       img,
				RetailerID:     sku,
				IsActive:       true,
			})
		} else {
			_ = a.DB.Model(&existing).Updates(map[string]any{
				"name":        p.Name,
				"description": stripHTMLTagsSimple(p.ShortDescription),
				"price":       priceCents,
				"image_url":   img,
				"retailer_id": sku,
			})
		}
		count++
	}
	return count, nil
}

func stripHTMLTagsSimple(s string) string {
	var out strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			out.WriteRune(' ')
			continue
		}
		if !inTag {
			out.WriteRune(r)
		}
	}
	return strings.TrimSpace(strings.Join(strings.Fields(out.String()), " "))
}

// CreateEcommerceOrder creates a new WhatsApp order and optionally generates + sends a Razorpay/Stripe payment link immediately.
func (a *App) CreateEcommerceOrder(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	var req struct {
		ContactID       string `json:"contact_id"`
		CustomerName    string `json:"customer_name"`
		PhoneNumber     string `json:"phone_number"`
		CustomerEmail   string `json:"customer_email"`
		ShippingAddress string `json:"shipping_address"`
		Currency        string `json:"currency"`
		Notes           string `json:"notes"`
		Items           []struct {
			ProductID string  `json:"product_id"`
			Name      string  `json:"name"`
			SKU       string  `json:"sku"`
			Qty       int     `json:"qty"`
			UnitPrice float64 `json:"unit_price"` // major units e.g. 999.00
		} `json:"items"`
		SendPaymentLink bool `json:"send_payment_link"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}
	if strings.TrimSpace(req.PhoneNumber) == "" || len(req.Items) == 0 {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Phone number and at least one item are required", nil, "")
	}

	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "INR"
	}

	var subtotal int64
	itemMaps := make([]map[string]any, 0, len(req.Items))
	for _, it := range req.Items {
		qty := it.Qty
		if qty <= 0 {
			qty = 1
		}
		unitCents := int64(math.Round(it.UnitPrice * 100))
		subtotal += unitCents * int64(qty)
		itemMaps = append(itemMaps, map[string]any{
			"product_id": it.ProductID,
			"name":       it.Name,
			"sku":        it.SKU,
			"qty":        qty,
			"unit_price": unitCents,
		})
	}

	var contactIDPtr *uuid.UUID
	var contact models.Contact
	if req.ContactID != "" {
		if uid, err := uuid.Parse(req.ContactID); err == nil {
			contactIDPtr = &uid
			_ = a.DB.Where("id = ? AND organization_id = ?", uid, orgID).First(&contact)
		}
	} else {
		cleanPhone := strings.TrimPrefix(strings.TrimSpace(req.PhoneNumber), "+")
		if err := a.DB.Where("organization_id = ? AND phone_number LIKE ?", orgID, "%"+cleanPhone).First(&contact).Error; err == nil {
			contactIDPtr = &contact.ID
		}
	}

	order := models.CommerceOrder{
		OrganizationID:  orgID,
		OrderNumber:     "NW-" + strings.ToUpper(uuid.New().String()[:6]),
		ContactID:       contactIDPtr,
		CustomerName:    strings.TrimSpace(req.CustomerName),
		PhoneNumber:     strings.TrimSpace(req.PhoneNumber),
		CustomerEmail:   strings.TrimSpace(req.CustomerEmail),
		ShippingAddress: strings.TrimSpace(req.ShippingAddress),
		Source:          "whatsapp",
		Items:           models.JSONB{"items": itemMaps},
		Subtotal:        subtotal,
		Currency:        currency,
		PaymentStatus:   "pending",
		OrderStatus:     "new",
		Notes:           strings.TrimSpace(req.Notes),
	}
	if err := a.DB.Create(&order).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to create order", nil, "")
	}

	paymentLinkErr := ""
	if req.SendPaymentLink {
		if err := a.generateAndSendOrderPaymentLink(context.Background(), orgID, &order); err != nil {
			paymentLinkErr = err.Error()
		}
	}

	return r.SendEnvelope(map[string]any{
		"order":              order,
		"payment_link_error": paymentLinkErr,
	})
}

// SendOrderPaymentLink generates a live Razorpay or Stripe payment link for an order and sends it on WhatsApp immediately.
func (a *App) SendOrderPaymentLink(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	orderID, err := parsePathUUID(r, "id", "order")
	if err != nil {
		return nil
	}
	order, err := findByIDAndOrg[models.CommerceOrder](a.DB, r, orderID, orgID, "Order")
	if err != nil {
		return nil
	}

	if err := a.generateAndSendOrderPaymentLink(context.Background(), orgID, order); err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, err.Error(), nil, "")
	}
	return r.SendEnvelope(map[string]any{
		"order":   order,
		"message": "Payment link created and sent on WhatsApp!",
	})
}

// UpdateEcommerceOrder updates order_status, payment_status, or tracking_number and optionally notifies customer on WhatsApp.
func (a *App) UpdateEcommerceOrder(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	orderID, err := parsePathUUID(r, "id", "order")
	if err != nil {
		return nil
	}
	order, err := findByIDAndOrg[models.CommerceOrder](a.DB, r, orderID, orgID, "Order")
	if err != nil {
		return nil
	}

	var req struct {
		OrderStatus    *string `json:"order_status"`
		PaymentStatus  *string `json:"payment_status"`
		TrackingNumber *string `json:"tracking_number"`
		NotifyCustomer bool    `json:"notify_customer"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	updates := map[string]any{}
	if req.OrderStatus != nil {
		updates["order_status"] = *req.OrderStatus
		order.OrderStatus = *req.OrderStatus
	}
	if req.PaymentStatus != nil {
		updates["payment_status"] = *req.PaymentStatus
		order.PaymentStatus = *req.PaymentStatus
		if *req.PaymentStatus == "paid" && order.PaidAt == nil {
			now := time.Now()
			updates["paid_at"] = &now
			order.PaidAt = &now
		}
	}
	if req.TrackingNumber != nil {
		updates["tracking_number"] = strings.TrimSpace(*req.TrackingNumber)
		order.TrackingNumber = strings.TrimSpace(*req.TrackingNumber)
	}
	if len(updates) > 0 {
		_ = a.DB.Model(order).Updates(updates)
	}

	if req.NotifyCustomer && order.PhoneNumber != "" {
		msg := fmt.Sprintf("📦 *Order Update (%s)*\n\nStatus: *%s*\nPayment: *%s*",
			order.OrderNumber, strings.ToUpper(order.OrderStatus), strings.ToUpper(order.PaymentStatus))
		if order.TrackingNumber != "" {
			msg += fmt.Sprintf("\n🚚 Tracking #: `%s`", order.TrackingNumber)
		}
		targetContact := &models.Contact{PhoneNumber: order.PhoneNumber}
		if order.ContactID != nil {
			targetContact.ID = *order.ContactID
		}
		_ = a.sendOrgWhatsAppText(context.Background(), orgID, targetContact, msg, map[string]any{
			"sent_by_ecommerce": true,
			"order_id":          order.ID.String(),
		})
	}

	return r.SendEnvelope(map[string]any{"order": order})
}

// SendProductToWhatsApp sends a clean formatted product card message directly to a WhatsApp phone number.
func (a *App) SendProductToWhatsApp(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	prodID, err := parsePathUUID(r, "id", "product")
	if err != nil {
		return nil
	}
	prod, err := findByIDAndOrg[models.CatalogProduct](a.DB, r, prodID, orgID, "Product")
	if err != nil {
		return nil
	}

	var req struct {
		PhoneNumber string `json:"phone_number"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}
	if strings.TrimSpace(req.PhoneNumber) == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Customer phone number is required", nil, "")
	}

	priceFormatted := fmt.Sprintf("%s %.2f", prod.Currency, float64(prod.Price)/100.0)
	msg := fmt.Sprintf("🛍️ *%s*\n💰 *Price:* %s\n", prod.Name, priceFormatted)
	if prod.Description != "" {
		desc := prod.Description
		if len(desc) > 220 {
			desc = desc[:217] + "..."
		}
		msg += "\n" + desc + "\n"
	}
	if prod.URL != "" {
		msg += "\n🔗 " + prod.URL
	}
	msg += "\n\nReply *BUY* to place an order and get an instant payment link!"

	contact := &models.Contact{PhoneNumber: strings.TrimSpace(req.PhoneNumber)}
	if err := a.sendOrgWhatsAppText(context.Background(), orgID, contact, msg, map[string]any{
		"sent_by_ecommerce": true,
		"product_id":        prod.ID.String(),
	}); err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Failed to send WhatsApp message: "+err.Error(), nil, "")
	}

	return r.SendEnvelope(map[string]string{"message": "Product sent on WhatsApp!"})
}

func (a *App) generateAndSendOrderPaymentLink(ctx context.Context, orgID uuid.UUID, order *models.CommerceOrder) error {
	var payIntegrations []models.OrgIntegration
	_ = a.DB.Where("organization_id = ? AND category = 'payments' AND is_enabled = true", orgID).Find(&payIntegrations)

	var activePay *models.OrgIntegration
	for _, p := range []string{"whatsapp_pay", "razorpay", "stripe"} {
		for i := range payIntegrations {
			if payIntegrations[i].Provider == p {
				activePay = &payIntegrations[i]
				break
			}
		}
		if activePay != nil {
			break
		}
	}
	if activePay == nil {
		return fmt.Errorf("connect WhatsApp Pay, Razorpay, or Stripe in Integrations first to generate payment links")
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	var linkID, linkURL string
	var err error

	switch activePay.Provider {
	case "whatsapp_pay":
		vpa := jsonbStr(activePay.Config, "upi_vpa")
		merchant := fallbackStr(jsonbStr(activePay.Config, "merchant_name"), "NexWhat Store")
		payCfg := jsonbStr(activePay.Config, "payment_configuration")
		if vpa != "" {
			amt := fmt.Sprintf("%.2f", float64(order.Subtotal)/100.0)
			linkID = "wapay-" + order.OrderNumber
			linkURL = fmt.Sprintf("upi://pay?pa=%s&pn=%s&am=%s&cu=%s&tn=%s",
				url.QueryEscape(vpa), url.QueryEscape(merchant), amt, fallbackStr(order.Currency, "INR"), url.QueryEscape("Order "+order.OrderNumber))
		} else if payCfg != "" {
			linkID = "meta-cfg-" + payCfg
			linkURL = "whatsapp://pay/" + url.PathEscape(payCfg)
		} else {
			err = fmt.Errorf("WhatsApp Pay requires a Meta Payment Configuration Name or Merchant UPI ID")
		}
	case "razorpay":
		linkID, linkURL, err = createRazorpayPaymentLink(ctxTimeout, activePay.Config, order)
	case "stripe":
		linkID, linkURL, err = createStripePaymentLink(ctxTimeout, activePay.Config, order)
	}
	if err != nil {
		return err
	}

	_ = a.DB.Model(order).Updates(map[string]any{
		"payment_provider": activePay.Provider,
		"payment_link_id":  linkID,
		"payment_link_url": linkURL,
		"payment_status":   "link_sent",
	})
	order.PaymentProvider = activePay.Provider
	order.PaymentLinkID = linkID
	order.PaymentLinkURL = linkURL
	order.PaymentStatus = "link_sent"

	amountStr := fmt.Sprintf("%s %.2f", order.Currency, float64(order.Subtotal)/100.0)
	msg := fmt.Sprintf(
		"💳 *Payment Link for Order %s*\n\nHi %s, please complete your payment of *%s* using the secure link below:\n\n🔗 %s\n\nOnce paid, you will receive an instant confirmation here!",
		order.OrderNumber,
		fallbackStr(order.CustomerName, "there"),
		amountStr,
		linkURL,
	)

	targetContact := &models.Contact{PhoneNumber: order.PhoneNumber}
	if order.ContactID != nil {
		targetContact.ID = *order.ContactID
	}
	_ = a.sendOrgWhatsAppText(ctxTimeout, orgID, targetContact, msg, map[string]any{
		"sent_by_ecommerce": true,
		"order_id":          order.ID.String(),
		"payment_link_url":  linkURL,
	})
	return nil
}

func fallbackStr(v, fb string) string {
	if strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fb
}

func createRazorpayPaymentLink(ctx context.Context, cfg models.JSONB, order *models.CommerceOrder) (string, string, error) {
	keyID := jsonbStr(cfg, "key_id")
	keySecret := jsonbStr(cfg, "key_secret")
	if keyID == "" || keySecret == "" {
		return "", "", fmt.Errorf("Razorpay Key ID and Key Secret are required")
	}

	payload := map[string]any{
		"amount":       order.Subtotal,
		"currency":     fallbackStr(order.Currency, "INR"),
		"description":  fmt.Sprintf("Order %s", order.OrderNumber),
		"reference_id": order.OrderNumber,
		"customer": map[string]string{
			"name":    fallbackStr(order.CustomerName, "WhatsApp Customer"),
			"contact": order.PhoneNumber,
			"email":   order.CustomerEmail,
		},
		"notify": map[string]bool{"sms": false, "email": order.CustomerEmail != ""},
	}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.razorpay.com/v1/payment_links", bytes.NewReader(b))
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(keyID+":"+keySecret)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("Razorpay HTTP %d: %s", resp.StatusCode, string(raw))
	}
	var out struct {
		ID       string `json:"id"`
		ShortURL string `json:"short_url"`
	}
	_ = json.Unmarshal(raw, &out)
	if out.ShortURL == "" {
		return "", "", fmt.Errorf("Razorpay did not return a payment link URL")
	}
	return out.ID, out.ShortURL, nil
}

func createStripePaymentLink(ctx context.Context, cfg models.JSONB, order *models.CommerceOrder) (string, string, error) {
	secretKey := jsonbStr(cfg, "secret_key")
	if secretKey == "" {
		return "", "", fmt.Errorf("Stripe Secret Key is required")
	}

	form := url.Values{
		"mode": {"payment"},
		"line_items[0][price_data][currency]":               {strings.ToLower(fallbackStr(order.Currency, "inr"))},
		"line_items[0][price_data][product_data][name]":     {fmt.Sprintf("Order %s", order.OrderNumber)},
		"line_items[0][price_data][unit_amount]":            {strconv.FormatInt(order.Subtotal, 10)},
		"line_items[0][quantity]":                           {"1"},
		"success_url":                                       {"https://nexwhat.nexteir.in/?payment=success"},
		"cancel_url":                                        {"https://nexwhat.nexteir.in/?payment=cancelled"},
		"client_reference_id":                               {order.ID.String()},
	}
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.stripe.com/v1/checkout/sessions", strings.NewReader(form.Encode()))
	req.Header.Set("Authorization", "Bearer "+secretKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("Stripe HTTP %d: %s", resp.StatusCode, string(raw))
	}
	var out struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	_ = json.Unmarshal(raw, &out)
	if out.URL == "" {
		return "", "", fmt.Errorf("Stripe did not return a checkout URL")
	}
	return out.ID, out.URL, nil
}
