<script setup lang="ts">
import { ref, computed, onMounted, onActivated, onDeactivated } from 'vue'
import { useRouter } from 'vue-router'
import {
  ecommerceService,
  type EcommerceProductItem,
  type EcommerceOrderItem
} from '@/services/api'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { toast } from 'vue-sonner'
import {
  ShoppingBag,
  Package,
  CreditCard,
  Plus,
  RefreshCw,
  Search,
  Send,
  Trash2,
  Eye,
  X,
  ExternalLink,
  Plug,
  CheckCircle2,
  Clock,
  Truck
} from 'lucide-vue-next'

const router = useRouter()

const loading = ref(true)
const syncing = ref(false)
const activeTab = ref<'products' | 'orders'>('products')
const searchQuery = ref('')

const products = ref<EcommerceProductItem[]>([])
const orders = ref<EcommerceOrderItem[]>([])
const connectedProviders = ref<Record<string, boolean>>({})
const stats = ref({
  total_products: 0,
  total_orders: 0,
  paid_orders: 0,
  pending_payment: 0,
  total_revenue: 0
})

// Add Product Drawer
const showProductDrawer = ref(false)
const savingProduct = ref(false)
const productForm = ref({
  name: '',
  description: '',
  price: 999,
  currency: 'INR',
  sku: '',
  image_url: '',
  url: ''
})

// Create Order Drawer
const showOrderDrawer = ref(false)
const savingOrder = ref(false)
const orderForm = ref({
  customer_name: '',
  phone_number: '',
  customer_email: '',
  shipping_address: '',
  product_id: '',
  qty: 1,
  custom_item_name: '',
  custom_unit_price: 999,
  currency: 'INR',
  send_payment_link: true
})

// Send Product on WhatsApp Modal
const sendProductModal = ref<EcommerceProductItem | null>(null)
const sendProductPhone = ref('')
const sendingProduct = ref(false)

// Order Detail Right-Side Drawer
const selectedOrder = ref<EcommerceOrderItem | null>(null)
const sendingPaymentLink = ref(false)
const updatingOrder = ref(false)
const trackingInput = ref('')

async function loadHub(silent = false) {
  if (!silent && products.value.length === 0 && orders.value.length === 0) loading.value = true
  try {
    const res = await ecommerceService.getHub()
    const payload = (res.data as any)?.data || res.data
    products.value = payload?.products || []
    orders.value = payload?.orders || []
    connectedProviders.value = payload?.connected_providers || {}
    if (payload?.stats) stats.value = payload.stats
    if (selectedOrder.value) {
      const updated = orders.value.find(o => o.id === selectedOrder.value?.id)
      if (updated) {
        selectedOrder.value = updated
        trackingInput.value = updated.tracking_number || ''
      }
    }
  } catch (err: any) {
    if (!silent) toast.error(err?.response?.data?.message || 'Failed to load E-Commerce Hub')
  } finally {
    loading.value = false
  }
}

const hasStoreConnected = computed(() => !!(connectedProviders.value.shopify || connectedProviders.value.woocommerce))
const hasPaymentConnected = computed(() => !!(connectedProviders.value.whatsapp_pay || connectedProviders.value.razorpay || connectedProviders.value.stripe))

const filteredProducts = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return products.value
  return products.value.filter(p => `${p.name} ${p.retailer_id} ${p.description || ''}`.toLowerCase().includes(q))
})

const filteredOrders = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return orders.value
  return orders.value.filter(o =>
    `${o.order_number} ${o.customer_name} ${o.phone_number} ${o.order_status} ${o.payment_status}`.toLowerCase().includes(q)
  )
})

function formatMoney(cents: number, currency = 'INR') {
  const sym = currency === 'INR' ? '₹' : currency === 'USD' ? '$' : currency + ' '
  return `${sym}${(Number(cents || 0) / 100).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
}

async function handleSyncStore() {
  syncing.value = true
  try {
    const res = await ecommerceService.syncProducts()
    const msg = (res.data as any)?.data?.message || 'Products synced!'
    toast.success(msg)
    await loadHub(true)
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Connect Shopify or WooCommerce in Integrations first')
  } finally {
    syncing.value = false
  }
}

async function handleCreateProduct() {
  if (!productForm.value.name.trim()) return toast.error('Product name is required')
  savingProduct.value = true
  try {
    await ecommerceService.createProduct({
      name: productForm.value.name,
      description: productForm.value.description,
      price: Number(productForm.value.price) || 0,
      currency: productForm.value.currency,
      sku: productForm.value.sku,
      image_url: productForm.value.image_url,
      url: productForm.value.url
    })
    toast.success('Product added & linked to AI Agents!')
    showProductDrawer.value = false
    productForm.value = { name: '', description: '', price: 999, currency: 'INR', sku: '', image_url: '', url: '' }
    await loadHub(true)
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to add product')
  } finally {
    savingProduct.value = false
  }
}

async function handleDeleteProduct(p: EcommerceProductItem) {
  if (!confirm(`Delete product "${p.name}"?`)) return
  try {
    await ecommerceService.deleteProduct(p.id)
    products.value = products.value.filter(x => x.id !== p.id)
    toast.success('Product removed')
  } catch {
    toast.error('Failed to delete product')
  }
}

function openSendProductModal(p: EcommerceProductItem) {
  sendProductModal.value = p
  sendProductPhone.value = ''
}

async function submitSendProductWA() {
  if (!sendProductModal.value || !sendProductPhone.value.trim()) {
    toast.error('Enter a WhatsApp phone number with country code')
    return
  }
  sendingProduct.value = true
  try {
    await ecommerceService.sendProductToWhatsApp(sendProductModal.value.id, sendProductPhone.value.trim())
    toast.success(`Sent "${sendProductModal.value.name}" to ${sendProductPhone.value.trim()} on WhatsApp!`)
    sendProductModal.value = null
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to send product')
  } finally {
    sendingProduct.value = false
  }
}

async function handleCreateOrder() {
  if (!orderForm.value.phone_number.trim()) return toast.error('Customer phone number is required')
  let itemName = orderForm.value.custom_item_name.trim()
  let unitPrice = Number(orderForm.value.custom_unit_price) || 0
  let sku = ''
  if (orderForm.value.product_id) {
    const chosen = products.value.find(p => p.id === orderForm.value.product_id)
    if (chosen) {
      itemName = chosen.name
      unitPrice = chosen.price / 100
      sku = chosen.retailer_id
    }
  }
  if (!itemName) return toast.error('Select a product or enter an item name')

  savingOrder.value = true
  try {
    const res = await ecommerceService.createOrder({
      customer_name: orderForm.value.customer_name,
      phone_number: orderForm.value.phone_number,
      customer_email: orderForm.value.customer_email,
      shipping_address: orderForm.value.shipping_address,
      currency: orderForm.value.currency,
      send_payment_link: orderForm.value.send_payment_link && hasPaymentConnected.value,
      items: [{ product_id: orderForm.value.product_id, name: itemName, sku, qty: Number(orderForm.value.qty) || 1, unit_price: unitPrice }]
    })
    const payload = (res.data as any)?.data || res.data
    if (payload?.payment_link_error) {
      toast.warning(`Order created, but payment link failed: ${payload.payment_link_error}`)
    } else {
      toast.success(orderForm.value.send_payment_link && hasPaymentConnected.value ? 'Order created & payment link sent on WhatsApp!' : 'Order created!')
    }
    showOrderDrawer.value = false
    activeTab.value = 'orders'
    await loadHub(true)
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to create order')
  } finally {
    savingOrder.value = false
  }
}

function openOrderDrawer(order: EcommerceOrderItem) {
  selectedOrder.value = order
  trackingInput.value = order.tracking_number || ''
}

async function handleSendPaymentLink(order: EcommerceOrderItem) {
  sendingPaymentLink.value = true
  try {
    const res = await ecommerceService.sendPaymentLink(order.id)
    const payload = (res.data as any)?.data || res.data
    if (payload?.order) selectedOrder.value = payload.order
    toast.success('Payment link generated & sent on WhatsApp!')
    await loadHub(true)
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Connect Razorpay or Stripe in Integrations first')
  } finally {
    sendingPaymentLink.value = false
  }
}

async function handleUpdateOrder(order: EcommerceOrderItem, patch: { order_status?: string; payment_status?: string; tracking_number?: string; notify_customer?: boolean }) {
  updatingOrder.value = true
  try {
    const res = await ecommerceService.updateOrder(order.id, patch)
    const payload = (res.data as any)?.data || res.data
    if (payload?.order) selectedOrder.value = payload.order
    toast.success(patch.notify_customer ? 'Order updated & customer notified on WhatsApp!' : 'Order updated')
    await loadHub(true)
  } catch {
    toast.error('Failed to update order')
  } finally {
    updatingOrder.value = false
  }
}

onMounted(() => loadHub(false))
onActivated(() => loadHub(true))
onDeactivated(() => {
  selectedOrder.value = null
  showProductDrawer.value = false
  showOrderDrawer.value = false
  sendProductModal.value = null
})
</script>

<template>
  <div class="p-6 max-w-[1440px] mx-auto space-y-5">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white light:text-slate-900 tracking-tight flex items-center gap-2.5">
          <span class="h-9 w-9 rounded-xl bg-[#0A4740] text-emerald-300 flex items-center justify-center">
            <ShoppingBag class="h-5 w-5" />
          </span>
          E-Commerce Hub
        </h1>
        <p class="text-sm text-slate-400 light:text-slate-500 mt-1">
          WhatsApp product catalog, Shopify/WooCommerce sync, orders, and instant Razorpay/Stripe payment collection — automatically linked to your AI Agents.
        </p>
      </div>

      <div class="flex items-center gap-2 flex-wrap shrink-0">
        <Button variant="outline" size="sm" class="h-10 gap-1.5" @click="router.push('/integrations')">
          <Plug class="h-3.5 w-3.5 text-emerald-600" />
          Connect Store / Payments
        </Button>
        <Button
          v-if="hasStoreConnected"
          variant="outline"
          size="sm"
          class="h-10 gap-1.5"
          :disabled="syncing"
          @click="handleSyncStore"
        >
          <RefreshCw :class="['h-3.5 w-3.5', syncing && 'animate-spin']" />
          {{ syncing ? 'Syncing...' : 'Sync Store' }}
        </Button>
        <Button
          size="sm"
          class="h-10 px-4 bg-[#0A4740] hover:bg-[#083832] text-white gap-1.5 font-semibold"
          @click="activeTab === 'products' ? (showProductDrawer = true) : (showOrderDrawer = true)"
        >
          <Plus class="h-4 w-4" />
          {{ activeTab === 'products' ? 'Add Product' : 'New Order' }}
        </Button>
      </div>
    </div>

    <!-- KPI Strip -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
      <div class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white px-4 py-3.5 flex items-center justify-between">
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-400 light:text-slate-500">Products</div>
          <div class="text-2xl font-bold text-white light:text-slate-900 mt-0.5">{{ stats.total_products }}</div>
        </div>
        <span class="h-9 w-9 rounded-xl bg-emerald-500/10 text-emerald-600 flex items-center justify-center"><Package class="h-4.5 w-4.5" /></span>
      </div>
      <div class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white px-4 py-3.5 flex items-center justify-between">
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-400 light:text-slate-500">Total Orders</div>
          <div class="text-2xl font-bold text-white light:text-slate-900 mt-0.5">{{ stats.total_orders }}</div>
        </div>
        <span class="h-9 w-9 rounded-xl bg-teal-500/10 text-teal-600 flex items-center justify-center"><ShoppingBag class="h-4.5 w-4.5" /></span>
      </div>
      <div class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white px-4 py-3.5 flex items-center justify-between">
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-400 light:text-slate-500">Pending Payment</div>
          <div class="text-2xl font-bold text-amber-500 mt-0.5">{{ stats.pending_payment }}</div>
        </div>
        <span class="h-9 w-9 rounded-xl bg-amber-500/10 text-amber-500 flex items-center justify-center"><Clock class="h-4.5 w-4.5" /></span>
      </div>
      <div class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white px-4 py-3.5 flex items-center justify-between">
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-400 light:text-slate-500">Collected Revenue</div>
          <div class="text-2xl font-bold text-emerald-600 mt-0.5">{{ formatMoney(stats.total_revenue, 'INR') }}</div>
        </div>
        <span class="h-9 w-9 rounded-xl bg-emerald-500/10 text-emerald-600 flex items-center justify-center"><CreditCard class="h-4.5 w-4.5" /></span>
      </div>
    </div>

    <!-- Tabs + Search -->
    <div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
      <div class="flex items-center gap-2">
        <button
          type="button"
          @click="activeTab = 'products'"
          :class="[
            'px-4 h-10 rounded-xl text-xs font-semibold inline-flex items-center gap-2 border transition',
            activeTab === 'products'
              ? 'bg-[#0A4740] text-white border-[#0A4740]'
              : 'bg-white/[0.03] light:bg-white border-white/10 light:border-slate-200 text-slate-400 light:text-slate-600'
          ]"
        >
          <Package class="h-3.5 w-3.5" />
          Products ({{ products.length }})
        </button>
        <button
          type="button"
          @click="activeTab = 'orders'"
          :class="[
            'px-4 h-10 rounded-xl text-xs font-semibold inline-flex items-center gap-2 border transition',
            activeTab === 'orders'
              ? 'bg-[#0A4740] text-white border-[#0A4740]'
              : 'bg-white/[0.03] light:bg-white border-white/10 light:border-slate-200 text-slate-400 light:text-slate-600'
          ]"
        >
          <CreditCard class="h-3.5 w-3.5" />
          Orders &amp; Payments ({{ orders.length }})
        </button>
      </div>

      <div class="relative w-full md:w-72">
        <Search class="h-4 w-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
        <Input v-model="searchQuery" :placeholder="activeTab === 'products' ? 'Search products, SKU...' : 'Search orders, phone...'" class="pl-9 h-10 text-xs" />
      </div>
    </div>

    <!-- PRODUCTS DATATABLE -->
    <div v-if="activeTab === 'products'" class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white overflow-hidden">
      <div v-if="loading" class="py-16 text-center text-sm text-slate-400">Loading products...</div>
      <div v-else-if="filteredProducts.length === 0" class="p-14 text-center space-y-2">
        <Package class="h-10 w-10 text-emerald-500/60 mx-auto" />
        <div class="text-sm font-semibold text-white light:text-slate-900">No products in your E-Commerce Hub yet</div>
        <p class="text-xs text-slate-400 light:text-slate-500 max-w-md mx-auto">
          Add products manually or connect Shopify / WooCommerce in Integrations to sync your catalog. Every product is automatically shared with your AI Agents.
        </p>
      </div>
      <div v-else class="overflow-x-auto">
        <table class="w-full text-left border-collapse text-xs">
          <thead>
            <tr class="border-b border-white/[0.08] light:border-slate-200 bg-white/[0.02] light:bg-slate-50 text-[11px] font-semibold uppercase tracking-wider text-slate-400 light:text-slate-500">
              <th class="py-3.5 px-4">Product</th>
              <th class="py-3.5 px-3">SKU</th>
              <th class="py-3.5 px-3">Price</th>
              <th class="py-3.5 px-4 text-right">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/[0.06] light:divide-slate-100">
            <tr v-for="p in filteredProducts" :key="p.id" class="hover:bg-emerald-500/[0.04] light:hover:bg-emerald-50/50">
              <td class="py-3.5 px-4">
                <div class="flex items-center gap-3">
                  <img v-if="p.image_url" :src="p.image_url" :alt="p.name" class="h-10 w-10 rounded-lg object-cover border border-slate-200 shrink-0" />
                  <div v-else class="h-10 w-10 rounded-lg bg-emerald-500/10 text-emerald-600 flex items-center justify-center shrink-0"><Package class="h-4 w-4" /></div>
                  <div class="min-w-0">
                    <div class="font-semibold text-white light:text-slate-900">{{ p.name }}</div>
                    <div v-if="p.description" class="text-[11px] text-slate-400 light:text-slate-500 line-clamp-1 max-w-md">{{ p.description }}</div>
                  </div>
                </div>
              </td>
              <td class="py-3.5 px-3 font-mono text-slate-400 light:text-slate-600">{{ p.retailer_id }}</td>
              <td class="py-3.5 px-3 font-bold text-emerald-600">{{ formatMoney(p.price, p.currency) }}</td>
              <td class="py-3.5 px-4 text-right whitespace-nowrap">
                <div class="inline-flex items-center gap-1.5">
                  <Button size="sm" variant="outline" class="h-8 px-2.5 text-xs gap-1" @click="openSendProductModal(p)">
                    <Send class="h-3 w-3 text-emerald-600" /> Send on WA
                  </Button>
                  <Button size="sm" variant="ghost" class="h-8 w-8 p-0 text-rose-500 hover:bg-rose-500/10" @click="handleDeleteProduct(p)">
                    <Trash2 class="h-3.5 w-3.5" />
                  </Button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ORDERS & PAYMENTS DATATABLE -->
    <div v-else class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white overflow-hidden">
      <div v-if="filteredOrders.length === 0" class="p-14 text-center space-y-2">
        <CreditCard class="h-10 w-10 text-emerald-500/60 mx-auto" />
        <div class="text-sm font-semibold text-white light:text-slate-900">No orders yet</div>
        <p class="text-xs text-slate-400 light:text-slate-500 max-w-md mx-auto">
          Create a WhatsApp order to send a live Razorpay / Stripe payment link directly inside the customer's chat.
        </p>
      </div>
      <div v-else class="overflow-x-auto">
        <table class="w-full text-left border-collapse text-xs">
          <thead>
            <tr class="border-b border-white/[0.08] light:border-slate-200 bg-white/[0.02] light:bg-slate-50 text-[11px] font-semibold uppercase tracking-wider text-slate-400 light:text-slate-500">
              <th class="py-3.5 px-4">Order #</th>
              <th class="py-3.5 px-3">Customer</th>
              <th class="py-3.5 px-3">Amount</th>
              <th class="py-3.5 px-3">Payment</th>
              <th class="py-3.5 px-3">Order Status</th>
              <th class="py-3.5 px-4 text-right">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/[0.06] light:divide-slate-100">
            <tr v-for="o in filteredOrders" :key="o.id" @click="openOrderDrawer(o)" class="cursor-pointer hover:bg-emerald-500/[0.04] light:hover:bg-emerald-50/50">
              <td class="py-3.5 px-4 font-mono font-bold text-white light:text-slate-900">{{ o.order_number }}</td>
              <td class="py-3.5 px-3">
                <div class="font-semibold text-white light:text-slate-900">{{ o.customer_name || o.phone_number }}</div>
                <div class="text-[11px] text-slate-400 font-mono">{{ o.phone_number }}</div>
              </td>
              <td class="py-3.5 px-3 font-bold text-emerald-600">{{ formatMoney(o.subtotal, o.currency) }}</td>
              <td class="py-3.5 px-3">
                <span :class="[
                  'inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[11px] font-semibold capitalize',
                  o.payment_status === 'paid' ? 'bg-emerald-500/15 text-emerald-600' : o.payment_status === 'link_sent' ? 'bg-blue-500/15 text-blue-600' : 'bg-amber-500/15 text-amber-600'
                ]">
                  <CheckCircle2 v-if="o.payment_status === 'paid'" class="h-3 w-3" />
                  {{ o.payment_status.replace(/_/g, ' ') }}
                </span>
              </td>
              <td class="py-3.5 px-3 capitalize font-medium text-slate-300 light:text-slate-700">{{ o.order_status }}</td>
              <td class="py-3.5 px-4 text-right" @click.stop>
                <div class="inline-flex items-center gap-1.5">
                  <Button
                    v-if="o.payment_status !== 'paid'"
                    size="sm"
                    class="h-8 px-2.5 text-xs gap-1 bg-[#0A4740] hover:bg-[#083832] text-white"
                    @click="handleSendPaymentLink(o)"
                  >
                    <CreditCard class="h-3 w-3" /> Pay Link
                  </Button>
                  <Button size="sm" variant="outline" class="h-8 px-2.5 text-xs gap-1" @click="openOrderDrawer(o)">
                    <Eye class="h-3.5 w-3.5" /> View
                  </Button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ADD PRODUCT DRAWER -->
    <Teleport to="body">
      <div v-if="showProductDrawer" class="fixed inset-0 z-50 flex justify-end bg-black/45 backdrop-blur-[2px]">
        <aside class="w-full max-w-md h-full bg-[#0d121d] light:bg-white border-l border-white/10 light:border-slate-200 shadow-2xl flex flex-col">
          <div class="px-6 py-4 bg-[#0A4740] text-white flex items-center justify-between">
            <h2 class="text-base font-bold text-white">Add Product</h2>
            <button type="button" @click="showProductDrawer = false" class="h-8 w-8 rounded-lg bg-white/10 hover:bg-white/20 text-white flex items-center justify-center"><X class="h-4 w-4" /></button>
          </div>
          <div class="flex-1 overflow-y-auto p-6 space-y-4">
            <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Product Name *</label><Input v-model="productForm.name" placeholder="Cotton Kurti — Emerald" class="h-10 text-xs" /></div>
            <div class="grid grid-cols-2 gap-3">
              <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Price *</label><Input v-model.number="productForm.price" type="number" class="h-10 text-xs" /></div>
              <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Currency</label>
                <select v-model="productForm.currency" class="w-full h-10 rounded-xl border border-white/10 light:border-slate-200 bg-black/30 light:bg-white px-3 text-xs text-white light:text-slate-800">
                  <option value="INR">INR (₹)</option><option value="USD">USD ($)</option><option value="AED">AED</option>
                </select>
              </div>
            </div>
            <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">SKU (optional)</label><Input v-model="productForm.sku" placeholder="SKU-101" class="h-10 text-xs" /></div>
            <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Image URL (optional)</label><Input v-model="productForm.image_url" placeholder="https://..." class="h-10 text-xs" /></div>
            <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Product Page URL (optional)</label><Input v-model="productForm.url" placeholder="https://..." class="h-10 text-xs" /></div>
            <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Description</label><textarea v-model="productForm.description" rows="3" class="w-full rounded-xl border border-white/10 light:border-slate-200 bg-black/30 light:bg-white p-3 text-xs text-white light:text-slate-800" /></div>
          </div>
          <div class="px-6 py-4 border-t border-white/10 light:border-slate-200 flex justify-end gap-2">
            <Button variant="outline" class="h-10 text-xs" @click="showProductDrawer = false">Cancel</Button>
            <Button class="h-10 px-5 bg-[#0A4740] hover:bg-[#083832] text-white text-xs font-semibold" :disabled="savingProduct" @click="handleCreateProduct">{{ savingProduct ? 'Saving...' : 'Save Product' }}</Button>
          </div>
        </aside>
      </div>
    </Teleport>

    <!-- NEW ORDER DRAWER -->
    <Teleport to="body">
      <div v-if="showOrderDrawer" class="fixed inset-0 z-50 flex justify-end bg-black/45 backdrop-blur-[2px]">
        <aside class="w-full max-w-md h-full bg-[#0d121d] light:bg-white border-l border-white/10 light:border-slate-200 shadow-2xl flex flex-col">
          <div class="px-6 py-4 bg-[#0A4740] text-white flex items-center justify-between">
            <h2 class="text-base font-bold text-white">Create WhatsApp Order</h2>
            <button type="button" @click="showOrderDrawer = false" class="h-8 w-8 rounded-lg bg-white/10 hover:bg-white/20 text-white flex items-center justify-center"><X class="h-4 w-4" /></button>
          </div>
          <div class="flex-1 overflow-y-auto p-6 space-y-4">
            <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Customer Name</label><Input v-model="orderForm.customer_name" placeholder="Raj Sharma" class="h-10 text-xs" /></div>
            <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">WhatsApp Number *</label><Input v-model="orderForm.phone_number" placeholder="919876543210" class="h-10 text-xs" /></div>
            <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Customer Email</label><Input v-model="orderForm.customer_email" placeholder="raj@example.com" class="h-10 text-xs" /></div>
            <div v-if="products.length > 0" class="space-y-1">
              <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Select Product</label>
              <select v-model="orderForm.product_id" class="w-full h-10 rounded-xl border border-slate-200 bg-white px-3 text-xs text-slate-800">
                <option value="">— Custom Item —</option>
                <option v-for="p in products" :key="p.id" :value="p.id">{{ p.name }} ({{ formatMoney(p.price, p.currency) }})</option>
              </select>
            </div>
            <div v-if="!orderForm.product_id" class="grid grid-cols-2 gap-3">
              <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Item Name *</label><Input v-model="orderForm.custom_item_name" placeholder="Item name" class="h-10 text-xs" /></div>
              <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Unit Price</label><Input v-model.number="orderForm.custom_unit_price" type="number" class="h-10 text-xs" /></div>
            </div>
            <div class="grid grid-cols-2 gap-3">
              <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Quantity</label><Input v-model.number="orderForm.qty" type="number" min="1" class="h-10 text-xs" /></div>
              <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Currency</label>
                <select v-model="orderForm.currency" class="w-full h-10 rounded-xl border border-slate-200 bg-white px-3 text-xs text-slate-800">
                  <option value="INR">INR (₹)</option><option value="USD">USD ($)</option>
                </select>
              </div>
            </div>
            <div class="space-y-1"><label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Shipping Address</label><textarea v-model="orderForm.shipping_address" rows="2" class="w-full rounded-xl border border-slate-200 bg-white p-3 text-xs text-slate-800" /></div>
            <label v-if="hasPaymentConnected" class="flex items-center gap-2 text-xs font-semibold text-slate-700 cursor-pointer">
              <input type="checkbox" v-model="orderForm.send_payment_link" class="accent-emerald-600" />
              Immediately send Razorpay / Stripe Payment Link on WhatsApp
            </label>
          </div>
          <div class="px-6 py-4 border-t border-slate-200 flex justify-end gap-2">
            <Button variant="outline" class="h-10 text-xs" @click="showOrderDrawer = false">Cancel</Button>
            <Button class="h-10 px-5 bg-[#0A4740] hover:bg-[#083832] text-white text-xs font-semibold" :disabled="savingOrder" @click="handleCreateOrder">{{ savingOrder ? 'Creating...' : 'Create Order' }}</Button>
          </div>
        </aside>
      </div>
    </Teleport>

    <!-- RIGHT-SIDE ORDER DETAIL DRAWER -->
    <Teleport to="body">
      <div v-if="selectedOrder" class="fixed inset-0 z-50 flex justify-end bg-black/45 backdrop-blur-[2px]">
        <aside class="w-full max-w-lg h-full bg-[#0d121d] light:bg-white border-l border-white/10 light:border-slate-200 shadow-2xl flex flex-col">
          <div class="px-6 py-4 bg-[#0A4740] text-white flex items-center justify-between">
            <div>
              <h2 class="text-base font-bold text-white">Order {{ selectedOrder.order_number }}</h2>
              <div class="text-xs text-emerald-200">{{ selectedOrder.customer_name || selectedOrder.phone_number }} • {{ selectedOrder.phone_number }}</div>
            </div>
            <button type="button" @click="selectedOrder = null" class="h-8 w-8 rounded-lg bg-white/10 hover:bg-white/20 text-white flex items-center justify-center"><X class="h-4 w-4" /></button>
          </div>
          <div class="flex-1 overflow-y-auto p-6 space-y-5 text-xs">
            <div class="rounded-2xl border border-emerald-500/25 light:border-emerald-200 bg-emerald-500/5 light:bg-emerald-50/60 p-4 space-y-3">
              <div class="flex items-center justify-between">
                <span class="font-bold uppercase tracking-wider text-emerald-700">Payment ({{ formatMoney(selectedOrder.subtotal, selectedOrder.currency) }})</span>
                <span class="px-2.5 py-0.5 rounded-full bg-white text-emerald-700 font-bold capitalize">{{ selectedOrder.payment_status.replace(/_/g, ' ') }}</span>
              </div>
              <a v-if="selectedOrder.payment_link_url" :href="selectedOrder.payment_link_url" target="_blank" rel="noopener" class="inline-flex items-center gap-1.5 text-emerald-700 font-semibold hover:underline break-all">
                <ExternalLink class="h-3.5 w-3.5 shrink-0" /> {{ selectedOrder.payment_link_url }}
              </a>
              <div class="flex items-center gap-2 flex-wrap">
                <Button size="sm" class="h-9 bg-[#0A4740] hover:bg-[#083832] text-white gap-1.5 text-xs" :disabled="sendingPaymentLink" @click="handleSendPaymentLink(selectedOrder)">
                  <CreditCard class="h-3.5 w-3.5" /> {{ sendingPaymentLink ? 'Sending...' : 'Send Payment Link on WA' }}
                </Button>
                <Button v-if="selectedOrder.payment_status !== 'paid'" size="sm" variant="outline" class="h-9 text-xs" :disabled="updatingOrder" @click="handleUpdateOrder(selectedOrder, { payment_status: 'paid', order_status: 'confirmed', notify_customer: true })">
                  Mark Paid &amp; Notify
                </Button>
              </div>
            </div>

            <div class="space-y-2">
              <div class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Items</div>
              <div class="rounded-xl border border-slate-200 divide-y divide-slate-100">
                <div v-for="(it, idx) in (selectedOrder.items?.items || [])" :key="idx" class="px-3.5 py-2.5 flex items-center justify-between">
                  <div><strong>{{ it.name }}</strong> × {{ it.qty }}</div>
                  <div class="font-semibold">{{ formatMoney(it.unit_price * it.qty, selectedOrder.currency) }}</div>
                </div>
              </div>
            </div>

            <div v-if="selectedOrder.shipping_address" class="space-y-1">
              <div class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Shipping Address</div>
              <div class="p-3 rounded-xl bg-slate-50 border border-slate-200 text-slate-700">{{ selectedOrder.shipping_address }}</div>
            </div>

            <div class="space-y-3 pt-2 border-t border-slate-200">
              <div class="text-[11px] font-bold uppercase tracking-wider text-slate-400 flex items-center gap-1.5"><Truck class="h-3.5 w-3.5" /> Fulfillment &amp; Tracking</div>
              <div class="grid grid-cols-2 gap-2.5">
                <select :value="selectedOrder.order_status" @change="handleUpdateOrder(selectedOrder, { order_status: ($event.target as HTMLSelectElement).value, notify_customer: true })" class="h-10 rounded-xl border border-slate-200 bg-white px-3 text-xs font-semibold text-slate-800">
                  <option value="new">New</option><option value="confirmed">Confirmed</option><option value="packed">Packed</option><option value="shipped">Shipped</option><option value="delivered">Delivered</option><option value="cancelled">Cancelled</option>
                </select>
                <Input v-model="trackingInput" placeholder="Tracking number..." class="h-10 text-xs" />
              </div>
              <Button variant="outline" size="sm" class="h-9 text-xs w-full" :disabled="updatingOrder" @click="handleUpdateOrder(selectedOrder, { tracking_number: trackingInput, notify_customer: true })">
                Save Tracking &amp; Send WhatsApp Update
              </Button>
            </div>
          </div>
        </aside>
      </div>
    </Teleport>
    <!-- SEND PRODUCT ON WHATSAPP MODAL -->
    <Teleport to="body">
      <div v-if="sendProductModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-[2px] p-4">
        <div class="w-full max-w-md rounded-2xl bg-[#0d121d] light:bg-white border border-white/10 light:border-slate-200 shadow-2xl overflow-hidden">
          <div class="px-5 py-4 bg-[#0A4740] text-white flex items-center justify-between">
            <h3 class="text-sm font-bold text-white">Send Product on WhatsApp</h3>
            <button type="button" @click="sendProductModal = null" class="h-7 w-7 rounded-lg bg-white/10 hover:bg-white/20 text-white flex items-center justify-center"><X class="h-4 w-4" /></button>
          </div>
          <div class="p-5 space-y-4">
            <div class="p-3 rounded-xl bg-white/[0.03] light:bg-slate-50 border border-white/10 light:border-slate-200 text-xs">
              <div class="font-bold text-white light:text-slate-900">{{ sendProductModal.name }}</div>
              <div class="text-emerald-600 font-semibold mt-0.5">{{ formatMoney(sendProductModal.price, sendProductModal.currency) }}</div>
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Customer WhatsApp Number (with country code)</label>
              <Input v-model="sendProductPhone" autocomplete="off" placeholder="919876543210" class="h-10 text-xs" @keyup.enter="submitSendProductWA" />
            </div>
            <div class="flex justify-end gap-2">
              <Button variant="outline" size="sm" class="h-9 text-xs" @click="sendProductModal = null">Cancel</Button>
              <Button size="sm" class="h-9 px-4 bg-[#0A4740] hover:bg-[#083832] text-white text-xs font-semibold gap-1.5" :disabled="sendingProduct" @click="submitSendProductWA">
                <Send class="h-3.5 w-3.5" /> {{ sendingProduct ? 'Sending...' : 'Send Product' }}
              </Button>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
