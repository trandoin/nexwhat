package models

import (
	"time"

	"github.com/google/uuid"
)

// CommerceOrder represents a WhatsApp E-Commerce order (created from chat, catalog, AI Agent, or E-Commerce Hub)
// with integrated Razorpay / Stripe payment link tracking and fulfillment status.
type CommerceOrder struct {
	BaseModel
	OrganizationID  uuid.UUID  `gorm:"type:uuid;index;not null" json:"organization_id"`
	OrderNumber     string     `gorm:"size:40;index;not null" json:"order_number"`
	ContactID       *uuid.UUID `gorm:"type:uuid;index" json:"contact_id,omitempty"`
	CustomerName    string     `gorm:"size:255" json:"customer_name"`
	PhoneNumber     string     `gorm:"size:50;index" json:"phone_number"`
	CustomerEmail   string     `gorm:"size:255" json:"customer_email,omitempty"`
	ShippingAddress string     `gorm:"type:text" json:"shipping_address,omitempty"`
	Source          string     `gorm:"size:40;default:'whatsapp'" json:"source"` // whatsapp, ai_agent, shopify, woocommerce, manual
	Items           JSONB      `gorm:"type:jsonb;default:'{}'" json:"items"`    // {"items": [{"product_id","name","sku","qty","unit_price"}]}
	Subtotal        int64      `gorm:"not null;default:0" json:"subtotal"`      // in smallest currency unit (paise / cents)
	Currency        string     `gorm:"size:10;default:'INR'" json:"currency"`
	PaymentProvider string     `gorm:"size:40" json:"payment_provider,omitempty"` // razorpay, stripe, cod, manual
	PaymentLinkID   string     `gorm:"size:255;index" json:"payment_link_id,omitempty"`
	PaymentLinkURL  string     `gorm:"size:500" json:"payment_link_url,omitempty"`
	PaymentStatus   string     `gorm:"size:30;index;default:'pending'" json:"payment_status"` // pending, link_sent, paid, cod, refunded, failed
	OrderStatus     string     `gorm:"size:30;index;default:'new'" json:"order_status"`       // new, confirmed, packed, shipped, delivered, cancelled
	TrackingNumber  string     `gorm:"size:120" json:"tracking_number,omitempty"`
	Notes           string     `gorm:"type:text" json:"notes,omitempty"`
	PaidAt          *time.Time `json:"paid_at,omitempty"`
}

func (CommerceOrder) TableName() string {
	return "commerce_orders"
}
