<template>
  <div class="flex min-h-screen bg-gray-100">
    <AdminSidebar />

    <div class="flex-1 flex flex-col min-w-0">
      <header class="bg-white border-b border-gray-200 px-8 py-4 flex items-center justify-between">
        <div>
          <h2 class="text-xl font-bold text-gray-800">Manajemen Pengguna (User)</h2>
          <p class="text-xs text-gray-500">Daftar seluruh akun pengguna yang terdaftar di sistem</p>
        </div>
      </header>

      <main class="p-8 space-y-4">
        <!-- Search Toolbar -->
        <div class="bg-white p-4 rounded-xl border border-gray-200 shadow-sm flex items-center justify-between gap-4 text-xs">
          <div class="flex-1 max-w-md">
            <input
              v-model="searchQuery"
              @input="fetchUsers"
              type="text"
              placeholder="Cari berdasarkan nama atau email pengguna..."
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-[#233a95]"
            />
          </div>

          <div class="text-gray-500">
            Total Pengguna: <strong class="text-gray-900">{{ users.length }}</strong>
          </div>
        </div>

        <!-- Tabel User -->
        <div class="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
          <div class="overflow-x-auto text-xs">
            <table class="w-full text-left">
              <thead class="bg-gray-50 text-gray-500 font-semibold border-b border-gray-200">
                <tr>
                  <th class="p-4">ID</th>
                  <th class="p-4">Nama Lengkap</th>
                  <th class="p-4">Email</th>
                  <th class="p-4">No. HP / WA</th>
                  <th class="p-4">Alamat</th>
                  <th class="p-4">Role</th>
                  <th class="p-4">Terdaftar</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 text-gray-700">
                <tr v-for="u in users" :key="u.id" class="hover:bg-gray-50">
                  <td class="p-4 font-mono font-semibold">{{ u.id }}</td>
                  <td class="p-4 font-bold text-gray-900 flex items-center gap-2">
                    <div class="w-7 h-7 rounded-full bg-orange-100 text-[#233a95] flex items-center justify-center font-bold text-xs">
                      {{ u.name.charAt(0) }}
                    </div>
                    <span>{{ u.name }}</span>
                  </td>
                  <td class="p-4 font-mono text-gray-600">{{ u.email }}</td>
                  <td class="p-4">{{ u.phone || '-' }}</td>
                  <td class="p-4 max-w-xs truncate" :title="u.address">{{ u.address || '-' }}</td>
                  <td class="p-4">
                    <span
                      :class="[
                        'px-2.5 py-0.5 rounded-full text-[10px] font-bold uppercase',
                        u.role === 'admin' ? 'bg-purple-100 text-purple-800' : 'bg-blue-100 text-blue-800'
                      ]"
                    >
                      {{ u.role }}
                    </span>
                  </td>
                  <td class="p-4 text-gray-400">{{ formatDate(u.created_at) }}</td>
                </tr>

                <tr v-if="users.length === 0">
                  <td colspan="7" class="p-12 text-center text-gray-400">
                    Tidak ada pengguna ditemukan.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatDate } = useFormat()

const users = ref<any[]>([])
const searchQuery = ref('')

const fetchUsers = async () => {
  try {
    const params = new URLSearchParams()
    if (searchQuery.value) params.append('q', searchQuery.value)

    const res: any = await apiFetch(`/admin/users?${params.toString()}`)
    users.value = res.data || []
  } catch (err) {
    console.error('Error users:', err)
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/login')
    return
  }
  fetchUsers()
})
</script>
