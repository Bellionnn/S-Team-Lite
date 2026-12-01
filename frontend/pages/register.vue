<template>
  <div class="min-h-screen bg-[#1e3282] flex flex-col justify-between">
    <!-- Header Mini Dukamarket -->
    <header class="bg-white py-4 shadow-sm">
      <div class="w-full px-4 sm:px-6 lg:px-10 flex items-center justify-between">
        <NuxtLink to="/" class="flex items-center gap-1.5">
          <span class="text-2xl font-black text-[#233a95] tracking-tight lowercase">
            duka<span class="text-[#fcbe00]">market</span>
          </span>
          <span class="text-lg font-medium text-gray-800 ml-3">Create Account</span>
        </NuxtLink>
        <NuxtLink to="/login" class="text-xs text-[#233a95] hover:underline font-semibold">Already have an account? Sign In</NuxtLink>
      </div>
    </header>

    <main class="max-w-6xl mx-auto px-4 py-10 flex-1 w-full flex items-center justify-center md:justify-between">
      <!-- Left Hero Banner -->
      <div class="hidden md:flex flex-col text-white max-w-md">
        <div class="text-4xl font-black tracking-tight mb-4 leading-tight drop-shadow-md">
          Join DukaMarket Today
        </div>
        <p class="text-blue-100 text-sm leading-relaxed font-light">
          Experience seamless online shopping with thousands of electronic, sports, and fashion goods, free express delivery, and exclusive weekly member discounts.
        </p>
      </div>

      <!-- Right Register Card -->
      <div class="bg-white rounded-lg shadow-2xl p-8 w-full max-w-md border border-gray-100">
        <h2 class="text-xl font-extrabold text-gray-900 mb-5">Create New Account</h2>

        <div v-if="errorMessage" class="mb-4 p-3 bg-red-50 border border-red-200 text-red-700 text-xs rounded">
          {{ errorMessage }}
        </div>

        <form @submit.prevent="handleRegister" class="space-y-3.5 text-xs">
          <div>
            <label class="block text-gray-700 font-bold mb-1">Full Name</label>
            <input
              v-model="name"
              type="text"
              required
              placeholder="e.g. John Doe"
              class="w-full px-3.5 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95] text-sm"
            />
          </div>

          <div>
            <label class="block text-gray-700 font-bold mb-1">Email Address</label>
            <input
              v-model="email"
              type="email"
              required
              placeholder="name@example.com"
              class="w-full px-3.5 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95] text-sm"
            />
          </div>

          <div>
            <label class="block text-gray-700 font-bold mb-1">Phone Number</label>
            <input
              v-model="phone"
              type="text"
              placeholder="08xxxxxxxxxx"
              class="w-full px-3.5 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95] text-sm"
            />
          </div>

          <div>
            <label class="block text-gray-700 font-bold mb-1">Delivery Address</label>
            <input
              v-model="address"
              type="text"
              placeholder="City / Delivery Address"
              class="w-full px-3.5 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95] text-sm"
            />
          </div>

          <div>
            <label class="block text-gray-700 font-bold mb-1">Password</label>
            <input
              v-model="password"
              type="password"
              required
              placeholder="Minimum 6 characters"
              class="w-full px-3.5 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95] text-sm"
            />
          </div>

          <div>
            <label class="block text-gray-700 font-bold mb-1">Confirm Password</label>
            <input
              v-model="confirmPassword"
              type="password"
              required
              placeholder="Re-enter password"
              class="w-full px-3.5 py-2 border border-gray-300 rounded focus:outline-none focus:border-[#233a95] text-sm"
            />
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="w-full bg-[#fcbe00] hover:bg-[#e0a800] text-gray-950 py-3 rounded font-extrabold text-sm shadow-md transition disabled:opacity-50 tracking-wider uppercase mt-3"
          >
            <span v-if="loading">Creating account...</span>
            <span v-else>CREATE ACCOUNT</span>
          </button>
        </form>

        <div class="mt-6 pt-4 border-t border-gray-100 text-center text-xs text-gray-500">
          Already have an account?
          <NuxtLink to="/login" class="text-[#233a95] font-bold hover:underline ml-1">
            Sign In
          </NuxtLink>
        </div>
      </div>
    </main>

    <!-- Footer Mini -->
    <footer class="bg-black/20 text-white/70 py-4 text-center text-xs border-t border-white/10">
      Copyright © 2026 DukaMarket. All Rights Reserved.
    </footer>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()

const name = ref('')
const email = ref('')
const phone = ref('')
const address = ref('')
const password = ref('')
const confirmPassword = ref('')
const loading = ref(false)
const errorMessage = ref('')

const handleRegister = async () => {
  if (password.value !== confirmPassword.value) {
    errorMessage.value = 'Password confirmation does not match'
    return
  }

  loading.value = true
  errorMessage.value = ''

  const res = await authStore.register({
    name: name.value,
    email: email.value,
    password: password.value,
    phone: phone.value,
    address: address.value
  })

  loading.value = false

  if (res.success) {
    navigateTo('/')
  } else {
    errorMessage.value = res.message
  }
}
</script>
