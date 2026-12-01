<template>
  <div class="flex min-h-screen bg-gray-100">
    <AdminSidebar />

    <div class="flex-1 flex flex-col min-w-0">
      <header class="bg-white border-b border-gray-200 px-8 py-4 flex items-center justify-between">
        <div>
          <h2 class="text-xl font-bold text-gray-800">Master Product (Katalog Produk)</h2>
          <p class="text-xs text-gray-500">Kelola inventaris, harga promo, dan stok barang dagangan Shopee</p>
        </div>

        <button
          @click="openCreateModal"
          class="bg-[#233a95] hover:bg-[#1a2b6b] text-white px-4 py-2 rounded-lg text-xs font-bold transition flex items-center gap-1.5 shadow-sm"
        >
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"></path></svg>
          Tambah Produk Baru
        </button>
      </header>

      <main class="p-8 space-y-4">
        <!-- Search & Filter Toolbar -->
        <div class="bg-white p-4 rounded-xl border border-gray-200 shadow-sm flex flex-wrap items-center justify-between gap-4 text-xs">
          <div class="flex-1 max-w-md">
            <input
              v-model="searchQuery"
              @input="fetchProducts"
              type="text"
              placeholder="Cari berdasarkan nama produk..."
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-[#233a95]"
            />
          </div>

          <div class="text-gray-500">
            Total Produk: <strong class="text-gray-900">{{ products.length }} item</strong>
          </div>
        </div>

        <!-- Tabel Produk -->
        <div class="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
          <div class="overflow-x-auto text-xs">
            <table class="w-full text-left">
              <thead class="bg-gray-50 text-gray-500 font-semibold border-b border-gray-200">
                <tr>
                  <th class="p-4 w-12">ID</th>
                  <th class="p-4 w-20">Foto</th>
                  <th class="p-4">Nama Produk</th>
                  <th class="p-4">Kategori</th>
                  <th class="p-4">Harga Asli</th>
                  <th class="p-4">Harga Diskon</th>
                  <th class="p-4">Stok</th>
                  <th class="p-4">Terjual</th>
                  <th class="p-4">Flash Sale</th>
                  <th class="p-4 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 text-gray-700">
                <tr v-for="p in products" :key="p.id" class="hover:bg-gray-50">
                  <td class="p-4 font-mono font-semibold">{{ p.id }}</td>
                  <td class="p-4">
                    <img
                      :src="p.image_url"
                      :alt="p.name"
                      class="w-12 h-12 object-cover rounded border border-gray-200"
                    />
                  </td>
                  <td class="p-4 max-w-xs">
                    <div class="font-bold text-gray-900 line-clamp-1">{{ p.name }}</div>
                    <div class="text-[10px] text-gray-400 truncate">{{ p.description }}</div>
                  </td>
                  <td class="p-4">
                    <span class="bg-orange-50 text-[#233a95] px-2 py-0.5 rounded font-medium text-[11px]">
                      {{ p.category?.name || '-' }}
                    </span>
                  </td>
                  <td class="p-4 font-semibold text-gray-800">{{ formatRupiah(p.price) }}</td>
                  <td class="p-4 font-bold text-[#233a95]">
                    {{ p.discount_price > 0 ? formatRupiah(p.discount_price) : '-' }}
                  </td>
                  <td class="p-4">
                    <span :class="['font-bold', p.stock < 10 ? 'text-red-500' : 'text-gray-800']">
                      {{ p.stock }}
                    </span>
                  </td>
                  <td class="p-4 text-gray-600">{{ p.sold_count }}</td>
                  <td class="p-4">
                    <span
                      :class="[
                        'px-2 py-0.5 rounded-full text-[10px] font-bold uppercase',
                        p.is_flash_sale ? 'bg-amber-100 text-amber-800' : 'bg-gray-100 text-gray-400'
                      ]"
                    >
                      {{ p.is_flash_sale ? 'Ya' : 'Tidak' }}
                    </span>
                  </td>
                  <td class="p-4 text-right space-x-2">
                    <button
                      @click="openEditModal(p)"
                      class="px-2.5 py-1 bg-blue-50 text-blue-600 hover:bg-blue-100 rounded font-medium transition"
                    >
                      Edit
                    </button>
                    <button
                      @click="deleteProduct(p.id)"
                      class="px-2.5 py-1 bg-red-50 text-red-600 hover:bg-red-100 rounded font-medium transition"
                    >
                      Hapus
                    </button>
                  </td>
                </tr>

                <tr v-if="products.length === 0">
                  <td colspan="10" class="p-12 text-center text-gray-400">
                    Tidak ada produk ditemukan.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </main>
    </div>

    <!-- Modal Form Tambah / Edit Produk -->
    <div
      v-if="modalOpen"
      class="fixed inset-0 bg-black/60 z-50 flex items-center justify-center p-4 backdrop-blur-xs"
      @click.self="modalOpen = false"
    >
      <div class="bg-white rounded-xl max-w-xl w-full max-h-[90vh] overflow-y-auto p-6 shadow-2xl space-y-4 text-xs">
        <h3 class="font-bold text-base text-gray-900 pb-2 border-b">
          {{ isEdit ? 'Edit Produk' : 'Tambah Produk Baru' }}
        </h3>

        <form @submit.prevent="saveProduct" class="space-y-3">
          <div>
            <label class="block font-semibold text-gray-700 mb-1">Nama Produk</label>
            <input
              v-model="formData.name"
              type="text"
              required
              placeholder="Contoh: TWS Wireless Earphone Stereo"
              class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
            />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block font-semibold text-gray-700 mb-1">Kategori Produk</label>
              <select
                v-model.number="formData.category_id"
                required
                class="w-full px-3 py-2 border border-gray-300 rounded bg-white focus:outline-none focus:border-[#233a95]"
              >
                <option value="" disabled>Pilih Kategori</option>
                <option v-for="cat in categories" :key="cat.id" :value="cat.id">
                  {{ cat.name }}
                </option>
              </select>
            </div>

            <div>
              <label class="block font-semibold text-gray-700 mb-1">Stok Barang</label>
              <input
                v-model.number="formData.stock"
                type="number"
                min="0"
                required
                class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
              />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block font-semibold text-gray-700 mb-1">Harga Normal (Rp)</label>
              <input
                v-model.number="formData.price"
                type="number"
                min="0"
                required
                placeholder="100000"
                class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
              />
            </div>

            <div>
              <label class="block font-semibold text-gray-700 mb-1">Harga Diskon (Rp, opsional)</label>
              <input
                v-model.number="formData.discount_price"
                type="number"
                min="0"
                placeholder="75000"
                class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
              />
            </div>
          </div>

          <div>
            <label class="block font-semibold text-gray-700 mb-1">URL Gambar Produk</label>
            <input
              v-model="formData.image_url"
              type="url"
              required
              placeholder="https://images.unsplash.com/..."
              class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
            />
          </div>

          <div v-if="formData.image_url" class="p-2 border rounded bg-gray-50 flex items-center gap-3">
            <img :src="formData.image_url" class="w-12 h-12 object-cover rounded" />
            <span class="text-gray-400 text-[10px]">Preview foto produk</span>
          </div>

          <div>
            <label class="block font-semibold text-gray-700 mb-1">Deskripsi Lengkap Produk</label>
            <textarea
              v-model="formData.description"
              rows="3"
              placeholder="Tuliskan spesifikasi, keunggulan, dan kelengkapan produk"
              class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
            ></textarea>
          </div>

          <div class="flex items-center gap-2 pt-2">
            <input
              id="flashSaleCheck"
              v-model="formData.is_flash_sale"
              type="checkbox"
              class="rounded text-[#233a95] focus:ring-[#233a95]"
            />
            <label for="flashSaleCheck" class="font-semibold text-gray-700 cursor-pointer">
              Tampilkan di Banner Flash Sale Beranda
            </label>
          </div>

          <div class="pt-4 border-t flex justify-end gap-2">
            <button
              type="button"
              @click="modalOpen = false"
              class="px-4 py-2 border rounded hover:bg-gray-100 transition font-medium"
            >
              Batal
            </button>
            <button
              type="submit"
              class="px-5 py-2 bg-[#233a95] hover:bg-[#1a2b6b] text-white rounded font-bold transition shadow-sm"
            >
              {{ isEdit ? 'Simpan Perubahan' : 'Buat Produk' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah } = useFormat()
const toast = useToast()

const products = ref<any[]>([])
const categories = ref<any[]>([])
const searchQuery = ref('')

const modalOpen = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)

const formData = ref({
  category_id: 1,
  name: '',
  price: 0,
  discount_price: 0,
  stock: 10,
  image_url: '',
  description: '',
  is_flash_sale: false
})

const fetchProducts = async () => {
  try {
    const params = new URLSearchParams()
    if (searchQuery.value) params.append('q', searchQuery.value)
    const res: any = await apiFetch(`/products?${params.toString()}`)
    products.value = res.data || []
  } catch (err) {
    console.error('Error products:', err)
  }
}

const fetchCategories = async () => {
  try {
    const res: any = await apiFetch('/categories')
    categories.value = res.data || []
  } catch (err) {
    console.error('Error categories:', err)
  }
}

const openCreateModal = () => {
  isEdit.value = false
  editId.value = null
  formData.value = {
    category_id: categories.value[0]?.id || 1,
    name: '',
    price: 50000,
    discount_price: 35000,
    stock: 25,
    image_url: 'https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=600',
    description: '',
    is_flash_sale: false
  }
  modalOpen.value = true
}

const openEditModal = (p: any) => {
  isEdit.value = true
  editId.value = p.id
  formData.value = {
    category_id: p.category_id,
    name: p.name,
    price: p.price,
    discount_price: p.discount_price,
    stock: p.stock,
    image_url: p.image_url,
    description: p.description,
    is_flash_sale: p.is_flash_sale
  }
  modalOpen.value = true
}

const saveProduct = async () => {
  try {
    if (isEdit.value && editId.value) {
      await apiFetch(`/admin/products/${editId.value}`, {
        method: 'PUT',
        body: formData.value
      })
      toast.success('Produk berhasil diperbarui!', 'Produk')
    } else {
      await apiFetch('/admin/products', {
        method: 'POST',
        body: formData.value
      })
      toast.success('Produk baru berhasil ditambahkan!', 'Produk')
    }
    modalOpen.value = false
    await fetchProducts()
  } catch (err: any) {
    toast.error(err.data?.error || 'Gagal menyimpan produk', 'Gagal')
  }
}

const deleteProduct = async (id: number) => {
  if (!confirm('Apakah Anda yakin ingin menghapus produk ini?')) return
  try {
    await apiFetch(`/admin/products/${id}`, {
      method: 'DELETE'
    })
    await fetchProducts()
    toast.success('Produk berhasil dihapus', 'Produk')
  } catch (err: any) {
    toast.error(err.data?.error || 'Gagal menghapus produk', 'Gagal')
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/login')
    return
  }
  fetchProducts()
  fetchCategories()
})
</script>
