<template>
  <div class="flex min-h-screen bg-gray-100">
    <AdminSidebar />

    <div class="flex-1 flex flex-col min-w-0">
      <header class="bg-white border-b border-gray-200 px-8 py-4 flex items-center justify-between">
        <div>
          <h2 class="text-xl font-bold text-gray-800">Master Kategori</h2>
          <p class="text-xs text-gray-500">Kelola kategori produk dan ikon menu belanja Shopee</p>
        </div>

        <button
          @click="openCreateModal"
          class="bg-[#233a95] hover:bg-[#1a2b6b] text-white px-4 py-2 rounded-lg text-xs font-bold transition flex items-center gap-1.5 shadow-sm"
        >
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"></path></svg>
          Tambah Kategori Baru
        </button>
      </header>

      <main class="p-8">
        <div class="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
          <div class="overflow-x-auto text-xs">
            <table class="w-full text-left">
              <thead class="bg-gray-50 text-gray-500 font-semibold border-b border-gray-200">
                <tr>
                  <th class="p-4 w-16">ID</th>
                  <th class="p-4 w-24">Ikon</th>
                  <th class="p-4">Nama Kategori</th>
                  <th class="p-4">Slug</th>
                  <th class="p-4">Deskripsi</th>
                  <th class="p-4 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 text-gray-700">
                <tr v-for="cat in categories" :key="cat.id" class="hover:bg-gray-50">
                  <td class="p-4 font-mono font-semibold">{{ cat.id }}</td>
                  <td class="p-4">
                    <img
                      :src="cat.icon_url || 'https://images.unsplash.com/photo-1498049794561-7780e7231661?w=200'"
                      :alt="cat.name"
                      class="w-10 h-10 object-cover rounded-full border border-orange-200 p-0.5 bg-orange-50"
                    />
                  </td>
                  <td class="p-4 font-bold text-gray-900">{{ cat.name }}</td>
                  <td class="p-4 font-mono text-gray-500">{{ cat.slug }}</td>
                  <td class="p-4 text-gray-500 max-w-sm truncate" :title="cat.description">{{ cat.description || '-' }}</td>
                  <td class="p-4 text-right space-x-2">
                    <button
                      @click="openEditModal(cat)"
                      class="px-2.5 py-1 bg-blue-50 text-blue-600 hover:bg-blue-100 rounded font-medium transition"
                    >
                      Edit
                    </button>
                    <button
                      @click="deleteCategory(cat.id)"
                      class="px-2.5 py-1 bg-red-50 text-red-600 hover:bg-red-100 rounded font-medium transition"
                    >
                      Hapus
                    </button>
                  </td>
                </tr>

                <tr v-if="categories.length === 0">
                  <td colspan="6" class="p-12 text-center text-gray-400">
                    Belum ada kategori. Klik tombol di kanan atas untuk membuat.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </main>
    </div>

    <!-- Modal Form Tambah / Edit Kategori -->
    <div
      v-if="modalOpen"
      class="fixed inset-0 bg-black/60 z-50 flex items-center justify-center p-4 backdrop-blur-xs"
      @click.self="modalOpen = false"
    >
      <div class="bg-white rounded-xl max-w-md w-full p-6 shadow-2xl space-y-4 text-xs">
        <h3 class="font-bold text-base text-gray-900 pb-2 border-b">
          {{ isEdit ? 'Edit Kategori' : 'Tambah Kategori Baru' }}
        </h3>

        <form @submit.prevent="saveCategory" class="space-y-3">
          <div>
            <label class="block font-semibold text-gray-700 mb-1">Nama Kategori</label>
            <input
              v-model="formData.name"
              type="text"
              required
              placeholder="Contoh: Elektronik & Gadget"
              class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
            />
          </div>

          <div>
            <label class="block font-semibold text-gray-700 mb-1">Slug (URL)</label>
            <input
              v-model="formData.slug"
              type="text"
              placeholder="elektronik-gadget (opsional, auto-generate)"
              class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
            />
          </div>

          <div>
            <label class="block font-semibold text-gray-700 mb-1">URL Ikon / Gambar</label>
            <input
              v-model="formData.icon_url"
              type="url"
              placeholder="https://images.unsplash.com/..."
              class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
            />
          </div>

          <div v-if="formData.icon_url" class="flex items-center gap-3 p-2 bg-gray-50 rounded border">
            <img :src="formData.icon_url" class="w-10 h-10 object-cover rounded-full" />
            <span class="text-gray-500 text-[10px]">Preview Ikon Kategori</span>
          </div>

          <div>
            <label class="block font-semibold text-gray-700 mb-1">Deskripsi Kategori</label>
            <textarea
              v-model="formData.description"
              rows="2"
              placeholder="Penjelasan singkat kategori produk"
              class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
            ></textarea>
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
              {{ isEdit ? 'Simpan Perubahan' : 'Buat Kategori' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const toast = useToast()

const categories = ref<any[]>([])
const modalOpen = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)

const formData = ref({
  name: '',
  slug: '',
  icon_url: '',
  description: ''
})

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
    name: '',
    slug: '',
    icon_url: '',
    description: ''
  }
  modalOpen.value = true
}

const openEditModal = (cat: any) => {
  isEdit.value = true
  editId.value = cat.id
  formData.value = {
    name: cat.name,
    slug: cat.slug,
    icon_url: cat.icon_url,
    description: cat.description
  }
  modalOpen.value = true
}

const saveCategory = async () => {
  try {
    if (isEdit.value && editId.value) {
      await apiFetch(`/admin/categories/${editId.value}`, {
        method: 'PUT',
        body: formData.value
      })
      toast.success('Kategori berhasil diperbarui!', 'Kategori')
    } else {
      await apiFetch('/admin/categories', {
        method: 'POST',
        body: formData.value
      })
      toast.success('Kategori baru berhasil ditambahkan!', 'Kategori')
    }
    modalOpen.value = false
    await fetchCategories()
  } catch (err: any) {
    toast.error(err.data?.error || 'Gagal menyimpan kategori', 'Gagal')
  }
}

const deleteCategory = async (id: number) => {
  if (!confirm('Apakah Anda yakin ingin menghapus kategori ini?')) return
  try {
    await apiFetch(`/admin/categories/${id}`, {
      method: 'DELETE'
    })
    await fetchCategories()
    toast.success('Kategori berhasil dihapus', 'Kategori')
  } catch (err: any) {
    toast.error(err.data?.error || 'Gagal menghapus kategori', 'Gagal')
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/login')
    return
  }
  fetchCategories()
})
</script>
