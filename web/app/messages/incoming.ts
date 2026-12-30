export const incomingMessages = defineMessages({
  en: {
    title: "Incoming webhook",
    detail:
      "Only this saved rule can act on the chosen work item. Each event needs a unique UUID. Reuse it for retries.",
    paused: "Enable this rule to accept events.",
    key: "Work item key",
    issue: "Create credential",
    secret: "Bearer credential",
    warning: "Save this credential now. You won’t see it again.",
    save: "I saved the credential",
    revoke: "Revoke credential",
    question: "Stop new deliveries and cancel pending actions?",
    active: "Credential issued",
    instructions:
      "Send a POST request with the credential in the Authorization header as Bearer and a JSON body like this.",
  },
  id: {
    title: "Webhook masuk",
    detail:
      "Hanya aturan tersimpan ini yang dapat bertindak pada item kerja pilihan. Gunakan UUID unik untuk setiap kejadian dan pakai kembali saat mengirim ulang.",
    paused: "Aktifkan aturan ini untuk menerima kejadian.",
    key: "Kunci item kerja",
    issue: "Buat kredensial",
    secret: "Kredensial Bearer",
    warning: "Simpan kredensial ini sekarang. Kredensial tidak akan ditampilkan lagi.",
    save: "Saya sudah menyimpan kredensial",
    revoke: "Cabut kredensial",
    question: "Hentikan pengiriman baru dan batalkan tindakan yang tertunda?",
    active: "Kredensial diterbitkan",
    instructions:
      "Kirim permintaan POST dengan kredensial Bearer di header Authorization dan isi JSON seperti ini.",
  },
});
