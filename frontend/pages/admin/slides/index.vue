<template>
  <div class="flex min-h-screen bg-gray-100">
    <AdminSidebar />

    <div class="flex-1 flex flex-col min-w-0">
      <header class="bg-white border-b border-gray-200 px-8 py-4 flex items-center justify-between">
        <div>
          <h2 class="text-xl font-bold text-gray-800">Master Slide (Banner Promo)</h2>
          <p class="text-xs text-gray-500">Kelola gambar slide carousel di halaman utama Shopee</p>
        </div>

        <button
          @click="openCreateModal"
          class="bg-[#233a95] hover:bg-[#1a2b6b] text-white px-4 py-2 rounded-lg text-xs font-bold transition flex items-center gap-1.5 shadow-sm"
        >
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"></path></svg>
          Tambah Slide Baru
        </button>
      </header>

      <main class="p-8">
        <!-- Tabel Master Slide -->
        <div class="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
          <div class="overflow-x-auto text-xs">
            <table class="w-full text-left">
              <thead class="bg-gray-50 text-gray-500 font-semibold border-b border-gray-200">
                <tr>
                  <th class="p-4 w-16">Urutan</th>
                  <th class="p-4">Preview Gambar</th>
                  <th class="p-4">Judul Banner Promo</th>
                  <th class="p-4">Tautan Link</th>
                  <th class="p-4">Status</th>
                  <th class="p-4 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 text-gray-700">
                <tr v-for="s in slides" :key="s.id" class="hover:bg-gray-50">
                  <td class="p-4 font-bold text-center bg-gray-50/50">{{ s.order_num }}</td>
                  <td class="p-4">
                    <img
                      :src="s.image_url"
                      :alt="s.title"
                      class="w-36 h-16 object-cover rounded border border-gray-200 shadow-2xs"
                    />
                  </td>
                  <td class="p-4 font-semibold text-gray-900">{{ s.title }}</td>
                  <td class="p-4 font-mono text-gray-500">{{ s.link_url || '/' }}</td>
                  <td class="p-4">
                    <span
                      :class="[
                        'px-2.5 py-0.5 rounded-full text-[10px] font-bold uppercase',
                        s.is_active ? 'bg-emerald-100 text-emerald-800' : 'bg-gray-200 text-gray-600'
                      ]"
                    >
                      {{ s.is_active ? 'Aktif' : 'Non-Aktif' }}
                    </span>
                  </td>
                  <td class="p-4 text-right space-x-2">
                    <button
                      @click="openEditModal(s)"
                      class="px-2.5 py-1 bg-blue-50 text-blue-600 hover:bg-blue-100 rounded font-medium transition"
                    >
                      Edit
                    </button>
                    <button
                      @click="deleteSlide(s.id)"
                      class="px-2.5 py-1 bg-red-50 text-red-600 hover:bg-red-100 rounded font-medium transition"
                    >
                      Hapus
                    </button>
                  </td>
                </tr>

                <tr v-if="slides.length === 0">
                  <td colspan="6" class="p-12 text-center text-gray-400">
                    Belum ada slide banner. Klik tombol di kanan atas untuk menambah.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </main>
    </div>

    <!-- Modal Form Tambah / Edit Slide -->
    <div
      v-if="modalOpen"
      class="fixed inset-0 bg-black/60 z-50 flex items-center justify-center p-4 backdrop-blur-xs"
      @click.self="modalOpen = false"
    >
      <div class="bg-white rounded-xl max-w-md w-full p-6 shadow-2xl space-y-4 text-xs">
        <h3 class="font-bold text-base text-gray-900 pb-2 border-b">
          {{ isEdit ? 'Edit Slide Banner' : 'Tambah Slide Banner Baru' }}
        </h3>

        <form @submit.prevent="saveSlide" class="space-y-3">
          <div>
            <label class="block font-semibold text-gray-700 mb-1">Judul Banner Promo</label>
            <input
              v-model="formData.title"
              type="text"
              required
              placeholder="Contoh: Shopee Mantul Sale 90%"
              class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
            />
          </div>

          <div>
            <label class="block font-semibold text-gray-700 mb-1">URL Gambar (Image URL)</label>
            <input
              v-model="formData.image_url"
              type="url"
              required
              placeholder="https://images.unsplash.com/..."
              class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
            />
          </div>

          <!-- Preview Gambar -->
          <div v-if="formData.image_url" class="rounded overflow-hidden border border-gray-200">
            <img :src="formData.image_url" class="w-full h-24 object-cover" />
          </div>

          <div>
            <label class="block font-semibold text-gray-700 mb-1">Tautan Link</label>
            <input
              v-model="formData.link_url"
              type="text"
              placeholder="/products"
              class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
            />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block font-semibold text-gray-700 mb-1">Nomor Urutan</label>
              <input
                v-model.number="formData.order_num"
                type="number"
                class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
              />
            </div>
            <div>
              <label class="block font-semibold text-gray-700 mb-1">Status Tampil</label>
              <select
                v-model="formData.is_active"
                class="w-full px-3 py-2 border border-gray-300 rounded bg-white focus:outline-none focus:border-[#233a95]"
              >
                <option :value="true">Aktif (Tampilkan)</option>
                <option :value="false">Non-Aktif (Sembunyikan)</option>
              </select>
            </div>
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
              {{ isEdit ? 'Simpan Perubahan' : 'Buat Slide' }}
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

const slides = ref<any[]>([])
const modalOpen = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)

const formData = ref({
  title: '',
  image_url: '',
  link_url: '/products',
  order_num: 1,
  is_active: true
})

const fetchSlides = async () => {
  try {
    const res: any = await apiFetch('/admin/slides')
    slides.value = res.data || []
  } catch (err) {
    console.error('Error slides:', err)
  }
}

const openCreateModal = () => {
  isEdit.value = false
  editId.value = null
  formData.value = {
    title: '',
    image_url: '',
    link_url: '/products',
    order_num: (slides.value.length || 0) + 1,
    is_active: true
  }
  modalOpen.value = true
}

const openEditModal = (slide: any) => {
  isEdit.value = true
  editId.value = slide.id
  formData.value = {
    title: slide.title,
    image_url: slide.image_url,
    link_url: slide.link_url,
    order_num: slide.order_num,
    is_active: slide.is_active
  }
  modalOpen.value = true
}

const saveSlide = async () => {
  try {
    if (isEdit.value && editId.value) {
      await apiFetch(`/admin/slides/${editId.value}`, {
        method: 'PUT',
        body: formData.value
      })
      toast.success('Slide berhasil diperbarui!', 'Slide Banner')
    } else {
      await apiFetch('/admin/slides', {
        method: 'POST',
        body: formData.value
      })
      toast.success('Slide baru berhasil ditambahkan!', 'Slide Banner')
    }
    modalOpen.value = false
    await fetchSlides()
  } catch (err: any) {
    toast.error(err.data?.error || 'Gagal menyimpan slide', 'Gagal')
  }
}

const deleteSlide = async (id: number) => {
  if (!confirm('Apakah Anda yakin ingin menghapus slide ini?')) return
  try {
    await apiFetch(`/admin/slides/${id}`, {
      method: 'DELETE'
    })
    await fetchSlides()
    toast.success('Slide berhasil dihapus', 'Slide Banner')
  } catch (err: any) {
    toast.error(err.data?.error || 'Gagal menghapus slide', 'Gagal')
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/login')
    return
  }
  fetchSlides()
})
</script>
