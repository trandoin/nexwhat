export interface WhatsAppArticleSection {
  heading: string
  paragraphs: string[]
  bullets?: string[]
}

export interface WhatsAppArticle {
  slug: string
  title: string
  excerpt: string
  category: 'Cloud API' | 'Deliverability' | 'Pricing & Billing' | 'Automation' | 'Compliance & Security'
  readTime: string
  publishedAt: string
  author: string
  keyTakeaways: string[]
  sections: WhatsAppArticleSection[]
}

export const whatsappArticles: WhatsAppArticle[] = [
  {
    slug: 'whatsapp-business-app-vs-official-cloud-api',
    title: 'WhatsApp Business App vs. Official WhatsApp Cloud API: Which Does Your Business Need in 2026?',
    excerpt:
      'Compare the free WhatsApp Business mobile app with Meta’s official Cloud API on scalability, multi-agent inbox, automation, broadcast limits, and green tick verification.',
    category: 'Cloud API',
    readTime: '6 min read',
    publishedAt: 'December 18, 2026',
    author: 'NexWhat Editorial Team',
    keyTakeaways: [
      'The WhatsApp Business App caps broadcasts at 256 contacts and only delivers to users who saved your number.',
      'The Official WhatsApp Cloud API supports 100,000+ daily broadcasts, unlimited team agents, chatbots, and CRM webhooks.',
      'Migrating to the Cloud API via NexWhat takes under 3 minutes using Meta Embedded Signup with zero markup on Meta fees.'
    ],
    sections: [
      {
        heading: 'Why Growing Teams Outgrow the Free WhatsApp Business App',
        paragraphs: [
          'Most small businesses start with the free WhatsApp Business mobile app. It works well when one founder answers 20–30 inquiries a day, sets basic away messages, and labels chats manually.',
          'However, as soon as order volumes rise or multiple support and sales reps need to reply from the same number, the mobile app hits hard walls: broadcast lists are capped at 256 recipients (and silently fail if the customer did not save your number), there is no real analytics or SLA tracking, and automated chatbot flows are impossible.'
        ]
      },
      {
        heading: 'Key Differences at a Glance',
        paragraphs: [
          'Meta’s official WhatsApp Business Cloud API is hosted directly on Meta’s global servers and connected to platforms like NexWhat. Here is how it compares:'
        ],
        bullets: [
          'Broadcast Scale: Business App is limited to 256 saved contacts; Cloud API scales from 1,000 to 100,000+ unique users per 24 hours.',
          'Multi-Agent Team Inbox: Assign conversations to sales or support agents with role-based permissions, internal notes, and transfer tracking.',
          'Rich Interactive Templates: Send header images, videos, PDF invoices, call-to-action URLs, quick-reply buttons, and native WhatsApp Flows.',
          'Official Blue/Green Checkmark: Only Cloud API accounts are eligible for Meta Official Business Account verification.',
          'Compliance & Security: Zero risk of unofficial scraper bans because every message travels through Meta’s sanctioned Graph API.'
        ]
      },
      {
        heading: 'When Should You Upgrade to the Cloud API?',
        paragraphs: [
          'If you send promotional or order-update campaigns to more than 200 customers, have 2 or more team members handling customer queries, or want 24/7 automated lead qualification, moving to the Official WhatsApp Cloud API immediately pays for itself in higher open rates (up to 98%) and faster response times.'
        ]
      }
    ]
  },
  {
    slug: 'protect-whatsapp-quality-rating-prevent-bans',
    title: 'How to Protect Your WhatsApp Quality Rating & Prevent Number Bans During Broadcasts',
    excerpt:
      'Learn how Meta calculates your Green, Yellow, and Red quality ratings, why message pacing delays matter, and the exact opt-in practices that keep delivery rates above 97%.',
    category: 'Deliverability',
    readTime: '7 min read',
    publishedAt: 'December 15, 2026',
    author: 'NexWhat Deliverability Team',
    keyTakeaways: [
      'Meta monitors block rates, spam reports, and unread marketing spikes in real time to assign Green, Yellow, or Red quality ratings.',
      'Adding a 1–3 second pacing delay between outbound campaign messages mimics natural traffic and prevents sudden spam flags.',
      'Always include a clear Opt-Out button (e.g., "Stop Promotions") so uninterested users opt out instead of clicking "Report Spam".'
    ],
    sections: [
      {
        heading: 'How Meta’s Quality Rating System Works',
        paragraphs: [
          'Every phone number connected to the WhatsApp Business Platform receives a dynamic Quality Rating in Meta Business Manager: Green (High), Yellow (Medium), or Red (Low).',
          'If too many recipients block your number or tap "Report" within a short window, Meta drops your rating to Yellow or Red and may downgrade your 24-hour messaging tier or temporarily pause templates.'
        ]
      },
      {
        heading: '5 Proven Best Practices for Safe Bulk Campaigns',
        paragraphs: [
          'High-performing brands achieve 95%+ delivery and stay permanently in the Green zone by following five simple rules:'
        ],
        bullets: [
          'Use Controlled Message Pacing: Instead of blasting 5,000 messages in 10 seconds, use NexWhat’s built-in 1–5 second delay between messages and schedule campaigns during daytime business hours.',
          'Segment Your Audience: Send offers only to contacts who opted in or interacted recently rather than cold, purchased lists.',
          'Offer an Easy Unsubscribe Option: Adding a quick-reply "Unsubscribe" button drastically reduces spam reports because NexWhat automatically honors opt-outs.',
          'Warm Up New Numbers Gradually: Start with 200–500 engaged customers on day one before scaling to thousands.',
          'Personalize with Template Variables: Include the customer’s name or order detail so messages feel relevant, not generic.'
        ]
      }
    ]
  },
  {
    slug: 'direct-meta-billing-zero-markup-explained',
    title: 'Direct Meta Billing Explained: Why 0% Markup Saves Growing Businesses Thousands',
    excerpt:
      'Many WhatsApp BSPs add a 15%–30% hidden markup on every Meta conversation. Discover how Direct Meta Cloud API Billing eliminates middleman fees completely.',
    category: 'Pricing & Billing',
    readTime: '5 min read',
    publishedAt: 'December 10, 2026',
    author: 'NexWhat Product Team',
    keyTakeaways: [
      'Legacy BSPs often recharge prepaid wallets and mark up Meta’s official conversation rates by 15%–30%.',
      'With Direct Meta Billing, you attach your own card or UPI/netbanking directly inside Meta Business Manager and pay Meta’s exact published rate.',
      'Service conversations (user-initiated support replies within 24 hours) are free on WhatsApp Cloud API.'
    ],
    sections: [
      {
        heading: 'The Hidden Cost of Traditional WhatsApp BSPs',
        paragraphs: [
          'When comparing WhatsApp API providers, many businesses focus only on the monthly software fee and overlook the per-message markup. Traditional Business Solution Providers (BSPs) act as billing resellers—charging you ₹0.95 to ₹1.10 per marketing message when Meta’s actual rate is significantly lower.',
          'At 50,000 messages a month, a 20% markup quietly costs you ₹8,000–₹12,000 every single month in unnecessary middleman fees.'
        ]
      },
      {
        heading: 'How Direct Meta Billing Works in NexWhat',
        paragraphs: [
          'NexWhat connects directly to Meta’s Cloud API using your own Meta Business Manager account. You pay only a flat, predictable software subscription to NexWhat, while Meta bills your conversation usage directly at 0% markup.',
          'Plus, customer-initiated service conversations remain completely free, letting your support team resolve unlimited customer inquiries without worrying about per-ticket messaging charges.'
        ]
      }
    ]
  },
  {
    slug: 'whatsapp-template-categories-approval-guide',
    title: 'Complete Guide to WhatsApp Template Categories (Marketing, Utility & Authentication) and Fast Approval',
    excerpt:
      'Avoid template rejections and automatic recategorization by Meta. Learn exact formatting rules for Marketing, Utility, and Authentication templates.',
    category: 'Cloud API',
    readTime: '6 min read',
    publishedAt: 'December 5, 2026',
    author: 'NexWhat Solutions Architects',
    keyTakeaways: [
      'Meta enforces three strict categories: Marketing (promotions), Utility (order/account updates), and Authentication (OTPs).',
      'Never mix promotional language ("20% off your next order!") inside a Utility template—Meta’s automated reviewer will recategorize or reject it.',
      'Always provide realistic sample values for {{1}}, {{2}} placeholders when submitting templates for review.'
    ],
    sections: [
      {
        heading: 'Choosing the Right Template Category',
        paragraphs: [
          'Every business-initiated WhatsApp message outside the 24-hour customer service window must use a Meta-approved Message Template. Picking the right category keeps your costs low and approval times under 2 minutes:'
        ],
        bullets: [
          'Utility Templates: Strictly transactional—order confirmations, shipping updates, appointment reminders, and payment receipts.',
          'Authentication Templates: One-time passcodes (OTPs) for login verification and account recovery with one-tap autofill buttons.',
          'Marketing Templates: Product launches, festival offers, abandoned cart reminders, re-engagement nudges, and newsletters.'
        ]
      },
      {
        heading: 'Top Reasons Templates Get Rejected (and How to Fix Them)',
        paragraphs: [
          'Most rejections happen because of simple formatting mistakes: floating variables at the very start or end of a message, mismatched curly braces, URL shorteners (like bit.ly), or missing sample parameters. NexWhat’s template editor validates syntax and previews your header media before you click Submit to Meta.'
        ]
      }
    ]
  },
  {
    slug: 'automated-whatsapp-chatbots-and-native-flows',
    title: 'Building High-Converting Automated WhatsApp Chatbots & Native Flows Without Code',
    excerpt:
      'Turn WhatsApp into a 24/7 lead qualification and support engine using visual flow builders, keyword triggers, AI knowledge contexts, and seamless human agent handoffs.',
    category: 'Automation',
    readTime: '6 min read',
    publishedAt: 'November 28, 2026',
    author: 'NexWhat Automation Team',
    keyTakeaways: [
      'Combine deterministic button flows for structured tasks (booking, order tracking) with AI contexts for open-ended FAQs.',
      'Always configure a smooth human-agent transfer rule so complex or VIP queries route straight to your team inbox.',
      'Native WhatsApp Flows let customers fill multi-step forms without ever leaving the WhatsApp app.'
    ],
    sections: [
      {
        heading: 'Designing Flows Customers Actually Enjoy Using',
        paragraphs: [
          'The best WhatsApp chatbots are concise and interactive. Instead of sending walls of text, use 2–3 quick-reply buttons or a structured list menu so customers can tap their intent in one second.',
          'With NexWhat’s visual Chatbot Flow Builder, you can capture customer inputs into session variables, branch logic based on answers, call external webhooks, and automatically tag leads in your CRM.'
        ]
      },
      {
        heading: 'Human-in-the-Loop Escalation',
        paragraphs: [
          'Automation should never trap a frustrated customer. Configure keyword fallbacks (like "agent" or "help") and SLA timers so conversations escalate smoothly to an available team member with full chat context preserved.'
        ]
      }
    ]
  },
  {
    slug: 'whatsapp-business-security-dpdp-gdpr-compliance',
    title: 'WhatsApp Business Security & DPDP / GDPR Compliance Checklist for Enterprises',
    excerpt:
      'Protect customer PII, secure Meta webhooks, enforce RBAC, and stay compliant with India’s DPDP Act and GDPR while running WhatsApp Business at scale.',
    category: 'Compliance & Security',
    readTime: '5 min read',
    publishedAt: 'November 20, 2026',
    author: 'NexWhat Security Team',
    keyTakeaways: [
      'Encrypt Meta System User Access Tokens at rest (AES-256) and verify every incoming webhook using X-Hub-Signature-256.',
      'Enforce Role-Based Access Control (RBAC) so support agents only see assigned chats while admins manage billing and API keys.',
      'Maintain a clear Privacy Policy and User Data Deletion endpoint as required by Meta App Review and the DPDP Act.'
    ],
    sections: [
      {
        heading: 'Essential Security Architecture for WhatsApp Platforms',
        paragraphs: [
          'Customer conversations often contain phone numbers, delivery addresses, invoices, and support details. Treating WhatsApp security as an afterthought puts both your brand reputation and regulatory compliance at risk.'
        ],
        bullets: [
          'Cryptographic Webhook Verification: Reject any webhook payload that fails HMAC-SHA256 verification against your Meta App Secret.',
          'Least-Privilege Access (RBAC): Separate Agent, Manager, and Admin roles so sensitive exports and API keys stay locked down.',
          'Audit Logging: Track every campaign launch, role change, and credential update for full enterprise accountability.',
          'Automated Data Deletion & Opt-Out: Provide transparent opt-out mechanisms and documented data deletion workflows.'
        ]
      }
    ]
  }
]

export function getArticleBySlug(slug: string): WhatsAppArticle | undefined {
  return whatsappArticles.find((a) => a.slug === slug)
}
