<template>
  <main
    class="min-h-screen bg-[#F5F4EE] px-4 py-12 text-[#121212]"
    style="background-image: radial-gradient(circle, rgba(18,18,18,.24) 1.6px, transparent 1.9px); background-size: 12px 12px; background-attachment: fixed;"
  >
    <div class="mx-auto max-w-4xl">
      <div class="border-2 border-[#121212] bg-white p-6 shadow-[7px_7px_0_#121212] sm:p-8">
        <p class="mb-2 text-xs font-black uppercase tracking-[.2em] text-[#c62828]">
          [GS] Game Store
        </p>

        <h1 class="mb-3 text-3xl font-black uppercase">
          Deck Compatibility
        </h1>

        <p class="mb-8 text-sm leading-6 text-gray-600">
          Informasi kompatibilitas game dengan perangkat Steam Deck.
          Status setiap game akan ditampilkan setelah proses pengujian tersedia.
        </p>

        <div class="space-y-4">
          <section class="border-2 border-[#121212] p-5">
            <h2 class="mb-2 text-xl font-black text-green-700">Verified</h2>
            <p class="text-sm leading-6">
              Game telah diuji dan memenuhi standar kompatibilitas untuk pengalaman bermain yang baik.
            </p>
          </section>

          <section class="border-2 border-[#121212] p-5">
            <h2 class="mb-2 text-xl font-black text-blue-700">Playable</h2>
            <p class="text-sm leading-6">
              Game dapat dimainkan, tetapi mungkin memerlukan beberapa penyesuaian dari pemain.
            </p>
          </section>

          <section class="border-2 border-[#121212] p-5">
            <h2 class="mb-2 text-xl font-black text-[#c62828]">Belum Diverifikasi</h2>
            <p class="text-sm leading-6">
              Informasi pengujian kompatibilitas game tersebut belum tersedia di [GS] Game Store.
            </p>
          </section>
        </div>

        <NuxtLink
          to="/games"
          class="mt-8 inline-block border-2 border-[#121212] bg-[#c62828] px-6 py-3 font-black text-white shadow-[4px_4px_0_#121212] transition hover:-translate-y-1"
        >
          BACK TO STORE
        </NuxtLink>
      </div>
    </div>
  </main>
</template>
