<template>
  <div class="admin-users min-h-screen flex">
    <AdminSidebar />

    <div class="admin-main min-w-0 flex-1 flex flex-col">
      <header class="admin-header">
        <div>
          <div class="header-eyebrow">{{ t('admin.controlPanel') }}</div>
          <h1>{{ t('adminUsers.title') }}</h1>
          <p>{{ t('adminUsers.description') }}</p>
        </div>

        <div class="header-icon">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
            <path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" />
            <circle cx="9" cy="7" r="4" />
            <path d="M20 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75" />
          </svg>
        </div>
      </header>

      <main class="admin-content">
        <section class="welcome-panel">
          <div>
            <span class="panel-label">{{ t('adminUsers.directory') }}</span>
            <h2>{{ t('adminUsers.registered') }}</h2>
            <p>{{ t('adminUsers.accountInfo') }}</p>
          </div>
          <div class="panel-decoration">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
              <circle cx="12" cy="8" r="4" />
              <path d="M4 21a8 8 0 0 1 16 0" />
            </svg>
          </div>
        </section>

        <section class="stats-grid">
          <div class="stat-card">
            <div class="stat-icon blue">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" />
                <circle cx="9" cy="7" r="4" />
                <path d="M20 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75" />
              </svg>
            </div>
            <div>
              <span>{{ t('dashboard.users') }}</span>
              <strong>{{ users.length }}</strong>
              <small>{{ t('adminUsers.results') }}</small>
            </div>
          </div>

          <div class="stat-card">
            <div class="stat-icon purple">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M12 15l-2 5 2-1 2 1-2-5z" />
                <path d="M12 2l2.2 2.1 3-.1.8 2.9 2.5 1.7-1 2.8 1 2.8-2.5 1.7-.8 2.9-3-.1L12 21l-2.2-2.1-3 .1-.8-2.9-2.5-1.7 1-2.8-1-2.8L7 7.1l.8-2.9 3 .1L12 2z" />
                <path d="m9 11 2 2 4-4" />
              </svg>
            </div>
            <div>
              <span>{{ t('dashboard.administrator') }}</span>
              <strong>{{ users.filter(user => user.role === 'admin').length }}</strong>
              <small>{{ t('adminUsers.adminAccess') }}</small>
            </div>
          </div>

          <div class="stat-card">
            <div class="stat-icon green">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" />
                <circle cx="9" cy="7" r="4" />
                <path d="M16 11h6m-3-3v6" />
              </svg>
            </div>
            <div>
              <span>{{ t('admin.customers') }}</span>
              <strong>{{ users.filter(user => user.role !== 'admin').length }}</strong>
              <small>{{ t('adminUsers.standard') }}</small>
            </div>
          </div>
        </section>

        <section class="users-section">
          <div class="section-heading">
            <div>
            <h2>{{ t('adminUsers.list') }}</h2>
            <p>{{ t('adminUsers.listHint') }}</p>
            </div>
            <button class="refresh-button" type="button" @click="fetchUsers" :disabled="loading">
              <svg :class="{ spinning: loading }" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M20 7v5h-5M4 17v-5h5" />
                <path d="M5.6 9a7 7 0 0 1 11.5-2L20 12M4 12l2.9 5a7 7 0 0 0 11.5-2" />
              </svg>
            {{ t('common.refresh') }}
            </button>
          </div>

          <div class="toolbar">
            <div class="search-box">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <circle cx="11" cy="11" r="7" />
                <path d="m20 20-4-4" />
              </svg>
              <input
                v-model="searchQuery"
                @input="fetchUsers"
                type="text"
              :placeholder="t('adminUsers.search')"
              />
            <button v-if="searchQuery" type="button" @click="searchQuery = ''; fetchUsers()" :aria-label="t('adminUsers.clear')">
                &times;
              </button>
            </div>

            <div class="result-count">
            {{ t('adminUsers.showing') }} <strong>{{ users.length }}</strong> {{ (users.length === 1 ? t('header.user') : t('adminUsers.users')).toLowerCase() }}
            </div>
          </div>

          <div class="table-container">
            <div class="table-scroll">
              <table>
                <thead>
                  <tr>
                    <th class="id-column">ID</th>
                <th>{{ t('header.user') }}</th>
                <th>{{ t('register.email') }}</th>
                <th>{{ t('adminUsers.phone') }}</th>
                <th>{{ t('profile.address') }}</th>
                <th>{{ t('adminUsers.role') }}</th>
                <th>{{ t('adminUsers.joined') }}</th>
                  </tr>
                </thead>

                <tbody>
                  <tr v-for="u in users" :key="u.id">
                    <td class="user-id">#{{ u.id }}</td>

                    <td>
                      <div class="user-profile">
                        <div class="avatar">
                          {{ (u.name || '?').charAt(0).toUpperCase() }}
                        </div>
                        <span>{{ u.name || '-' }}</span>
                      </div>
                    </td>

                    <td class="email-cell">{{ u.email || '-' }}</td>
                    <td>{{ u.phone || '-' }}</td>
                    <td>
                      <span class="address-cell" :title="u.address">
                        {{ u.address || '-' }}
                      </span>
                    </td>

                    <td>
                      <span :class="['role-badge', u.role === 'admin' ? 'role-admin' : 'role-user']">
                        <span class="role-dot"></span>
                    {{ u.role === 'admin' ? t('header.admin') : !u.role || u.role === 'user' ? t('header.user') : u.role }}
                      </span>
                    </td>

                    <td class="date-cell">{{ formatDate(u.created_at) }}</td>
                  </tr>

                  <tr v-if="loading">
                    <td colspan="7" class="empty-state">
                      <div class="loading-indicator"></div>
                  <span>{{ t('adminUsers.loading') }}</span>
                    </td>
                  </tr>

                  <tr v-else-if="users.length === 0">
                    <td colspan="7" class="empty-state">
                      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
                        <circle cx="11" cy="11" r="7" />
                        <path d="m20 20-4-4M8 11h6" />
                      </svg>
                    <strong>{{ t('adminUsers.empty') }}</strong>
                    <span>{{ t('adminUsers.emptyHint') }}</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div class="table-footer">
            <span>{{ t('adminUsers.footer') }}</span>
            <span>{{ (users.length === 1 ? t('adminUsers.account') : t('adminUsers.accounts')).replace('{count}', String(users.length)) }}</span>
          </div>
        </section>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { t, language } = useLanguage()
const { formatDate: formatIndonesianDate } = useFormat()
const formatDate = (value: string) => language.value === 'English' && value
  ? new Date(value).toLocaleString('en-GB', { dateStyle: 'medium', timeStyle: 'short' })
  : formatIndonesianDate(value)

const users = ref<any[]>([])
const searchQuery = ref('')
const loading = ref(false)

const fetchUsers = async () => {
  loading.value = true

  try {
    const params = new URLSearchParams()
    if (searchQuery.value) params.append('q', searchQuery.value)

    const res: any = await apiFetch(`/admin/users?${params.toString()}`)
    users.value = res.data || []
  } catch (err) {
    console.error('Error users:', err)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }

  fetchUsers()
})
</script>

<style scoped>
.admin-users {
  background: #F5F4EE;
  color: #121212;
  font-family: Arial, Helvetica, sans-serif;
}

.admin-main {
  background: #F5F4EE;
}

.admin-header {
  box-sizing: border-box;
  width: 100%;
  min-height: 100px;
  padding: 22px 36px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  background: #FFFFFF;
  border-bottom: 4px solid #121212;
  box-shadow: 0 5px 0 #DC143C;
}

.header-eyebrow,
.panel-label {
  color: #E60012;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
}

.admin-header h1 {
  margin-top: 5px;
  color: #121212;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 23px;
  font-weight: normal;
}

.admin-header p {
  margin-top: 3px;
  color: #666666;
  font-size: 12px;
}

.admin-header > div:first-child {
  flex: 1;
  min-width: 0;
}

.header-icon {
  width: 46px;
  height: 46px;
  display: grid;
  place-items: center;
  color: #E60012;
  background: #F5F4EE;
  border: 1px solid #121212;
  border-radius: 2px;
}

.header-icon svg {
  width: 23px;
  height: 23px;
}

.admin-content {
  width: 100%;
  max-width: 1600px;
  margin: 0 auto;
  padding: 28px 34px 42px;
}

.welcome-panel {
  position: relative;
  min-height: 130px;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 25px 30px;
  background:
    radial-gradient(#D8D8D8 1px, transparent 1px),
    #FFFFFF;
  background-size: 8px 8px;
  border: 1px solid #121212;
  border-left: 4px solid #E60012;
  border-radius: 2px;
}

.welcome-panel h2 {
  margin: 8px 0 5px;
  color: #121212;
  font-size: 22px;
  font-weight: 800;
}

.welcome-panel p {
  margin: 0;
  color: #555555;
  font-size: 12px;
}

.panel-decoration {
  width: 105px;
  height: 105px;
  display: grid;
  place-items: center;
  color: #E60012;
  opacity: .35;
}

.panel-decoration svg {
  width: 90px;
  height: 90px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
  margin: 20px 0 26px;
}

.stat-card {
  min-height: 105px;
  display: flex;
  align-items: center;
  gap: 15px;
  padding: 19px;
  background: #FFFFFF;
  border: 1px solid #121212;
  border-top: 3px solid #121212;
  border-radius: 2px;
}

.stat-icon {
  width: 43px;
  height: 43px;
  flex-shrink: 0;
  display: grid;
  place-items: center;
  border: 1px solid #121212;
  border-radius: 2px;
}

.stat-icon svg {
  width: 22px;
  height: 22px;
}

.stat-icon.blue {
  color: #FFFFFF;
  background: #E60012;
}

.stat-icon.purple {
  color: #121212;
  background: #D8D8D8;
}

.stat-icon.green {
  color: #121212;
  background: #F5F4EE;
}

.stat-card span {
  display: block;
  margin-bottom: 4px;
  color: #666666;
  font-size: 11px;
}

.stat-card strong {
  display: block;
  color: #121212;
  font-size: 23px;
  line-height: 1.2;
}

.stat-card small {
  display: block;
  margin-top: 4px;
  color: #777777;
  font-size: 10px;
}

.users-section {
  overflow: hidden;
  background: #FFFFFF;
  border: 1px solid #121212;
  border-radius: 2px;
}

.section-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px 22px;
  border-bottom: 1px solid #121212;
}

.section-heading h2 {
  margin: 0 0 5px;
  color: #121212;
  font-size: 16px;
  font-weight: 800;
}

.section-heading p {
  margin: 0;
  color: #666666;
  font-size: 11px;
}

.refresh-button {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 9px 13px;
  color: #121212;
  background: #F5F4EE;
  border: 1px solid #121212;
  border-radius: 2px;
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
  transition: background .2s, color .2s;
}

.refresh-button:hover {
  background: #121212;
  color: #FFFFFF;
}

.refresh-button:disabled {
  opacity: .6;
  cursor: wait;
}

.refresh-button svg {
  width: 14px;
  height: 14px;
}

.spinning {
  animation: spin 1s linear infinite;
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  padding: 15px 22px;
  background: #F5F4EE;
  border-bottom: 1px solid #D8D8D8;
}

.search-box {
  width: 100%;
  max-width: 390px;
  height: 37px;
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 0 11px;
  background: #FFFFFF;
  border: 1px solid #121212;
  border-radius: 2px;
}

.search-box:focus-within {
  border-color: #E60012;
  box-shadow: 0 0 0 2px rgb(230 0 18 / 12%);
}

.search-box svg {
  width: 15px;
  height: 15px;
  flex-shrink: 0;
  color: #666666;
}

.search-box input {
  width: 100%;
  min-width: 0;
  color: #121212;
  background: transparent;
  border: 0;
  outline: none;
  font-size: 11px;
}

.search-box input::placeholder {
  color: #888888;
}

.search-box button {
  color: #E60012;
  background: transparent;
  border: 0;
  font-size: 19px;
  cursor: pointer;
}

.result-count {
  color: #666666;
  font-size: 11px;
  white-space: nowrap;
}

.result-count strong {
  color: #E60012;
}

.table-container {
  width: 100%;
}

.table-scroll {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  font-size: 11px;
}

thead {
  background: #121212;
}

th {
  padding: 14px 15px;
  color: #FFFFFF;
  font-size: 10px;
  font-weight: 800;
  white-space: nowrap;
  border-bottom: 1px solid #121212;
}

td {
  padding: 13px 15px;
  color: #333333;
  border-bottom: 1px solid #D8D8D8;
  white-space: nowrap;
}

tbody tr {
  transition: background .15s;
}

tbody tr:hover {
  background: #F5F4EE;
}

tbody tr:last-child td {
  border-bottom: 0;
}

.id-column {
  width: 65px;
}

.user-id {
  color: #E60012;
  font-family: monospace;
}

.user-profile {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 145px;
  color: #121212;
  font-weight: 800;
}

.avatar {
  width: 30px;
  height: 30px;
  flex-shrink: 0;
  display: grid;
  place-items: center;
  color: #FFFFFF;
  background: #121212;
  border: 1px solid #121212;
  border-radius: 2px;
  font-size: 11px;
}

.email-cell {
  color: #E60012;
}

.address-cell {
  display: block;
  max-width: 190px;
  overflow: hidden;
  color: #666666;
  text-overflow: ellipsis;
}

.role-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 8px;
  border: 1px solid #121212;
  border-radius: 2px;
  font-size: 9px;
  font-weight: 800;
  text-transform: uppercase;
}

.role-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.role-admin {
  color: #FFFFFF;
  background: #E60012;
}

.role-user {
  color: #121212;
  background: #D8D8D8;
}

.date-cell {
  color: #666666;
  white-space: nowrap;
}

.empty-state {
  height: 180px;
  color: #666666;
  text-align: center;
}

.empty-state svg {
  display: block;
  width: 30px;
  height: 30px;
  margin: 0 auto 10px;
  color: #E60012;
}

.empty-state strong,
.empty-state span {
  display: block;
}

.empty-state strong {
  margin-bottom: 5px;
  color: #121212;
  font-size: 12px;
}

.empty-state span {
  color: #777777;
  font-size: 10px;
}

.loading-indicator {
  width: 23px;
  height: 23px;
  margin: 0 auto 10px;
  border: 2px solid #D8D8D8;
  border-top-color: #E60012;
  border-radius: 50%;
  animation: spin .8s linear infinite;
}

.table-footer {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 13px 22px;
  color: #666666;
  background: #F5F4EE;
  border-top: 1px solid #D8D8D8;
  font-size: 10px;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@media (max-width: 900px) {
  .admin-header,
  .admin-content {
    padding-left: 22px;
    padding-right: 22px;
  }

  .stats-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 600px) {
  .admin-header {
    padding: 18px;
  }

  .admin-header h1 {
    font-size: 19px;
  }

  .admin-content {
    padding: 18px 12px 28px;
  }

  .welcome-panel {
    min-height: 115px;
    padding: 20px;
  }

  .welcome-panel h2 {
    font-size: 19px;
  }

  .panel-decoration {
    width: 65px;
    height: 65px;
  }

  .panel-decoration svg {
    width: 60px;
    height: 60px;
  }

  .section-heading,
  .toolbar {
    padding-left: 14px;
    padding-right: 14px;
  }

  .toolbar {
    align-items: stretch;
    flex-direction: column;
  }

  .search-box {
    max-width: none;
  }

  .result-count {
    text-align: right;
  }

  .table-footer {
    padding: 12px 14px;
  }
}
</style>
