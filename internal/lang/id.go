package lang

var indonesian = Text{
	// The names of the chat commands. Both sets work in every language.
	CmdSend:   "kirim",
	CmdOpen:   "buka",
	CmdSave:   "simpan",
	CmdCancel: "batal",
	CmdBurn:   "bakar",
	CmdHelp:   "bantuan",

	// The full screen: frame and key strips.
	Tagline:     " // DUA PIHAK // TANPA CATATAN",
	TooSmall:    "Perbesar jendela ini, minimal %d x %d.",
	KeysHome:    "N KATA BARU   J MASUKKAN KATA   L BAHASA   Q KELUAR",
	KeysNew:     "ENTER SAMBUNGKAN   R KATA LAIN   ESC KEMBALI",
	KeysEntry:   "SPASI KATA BERIKUT   PANAH GESER   CTRL+U HAPUS   CTRL+L DAFTAR   ESC KEMBALI",
	KeysConnect: "ESC BERHENTI",
	KeysRetry:   "ENTER COBA LAGI DENGAN KATA YANG SAMA   ESC KE AWAL",
	KeysEnded:   "TEKAN TOMBOL APA SAJA UNTUK MENUTUP",

	// Home.
	HomeLead:     "Jalur langsung terenkripsi untuk dua orang yang tahu 16 kata yang sama.",
	HomeNote:     "Tanpa akun. Tanpa riwayat. Begitu ditutup, semuanya hilang.",
	HomeNew:      "BUAT KATA BARU",
	HomeNewWhat:  "Kamu yang mulai. Beri 16 katanya ke lawan bicara.",
	HomeJoin:     "MASUKKAN KATA",
	HomeJoinWhat: "Kamu sudah punya 16 kata dari lawan bicara.",
	HomeLang:     "ENGLISH",
	HomeLangWhat: "Change to English.",
	HomeQuit:     "KELUAR",
	HomeQuitWhat: "Tutup SafeComms.",
	HomeLangNote: "Bahasa tidak disimpan. Langsung pilih: safecomms --lang id",

	// New words.
	NewTitle: "16 KATA KAMU",
	NewGive:  "Sampaikan ke lawan bicara saat bertemu langsung atau lewat telepon.",
	NewNever: "Jangan lewat aplikasi chat atau email.",
	NewWhy:   " Siapa pun yang punya kata ini",
	NewWhy2:  "bisa menyamar sebagai salah satu dari kalian.",
	NewReady: "KALAU KEDUANYA SIAP, TEKAN ENTER.",
	NewWait:  "Saluran menunggu lawan bicara selama 30 detik.",

	// Entering words. The %s of WordOther is ListEnglish or ListIndonesian.
	EntryTitle:     "MASUKKAN 16 KATA",
	EntryHow:       "Cukup huruf-huruf awalnya. Spasi mengisi katanya, lalu lanjut.",
	EntryPaste:     "Bisa juga menempel ke-16 kata sekaligus.",
	EntryCount:     "%d DARI 16",
	EntryList:      "DAFTAR KATA: %s (CTRL+L)",
	EntryReady:     "16 DARI 16. KALAU KEDUANYA SIAP, TEKAN ENTER.",
	EntryWithin:    "Lawan bicara harus menekan Enter dalam 30 detik yang sama.",
	ListEnglish:    "INGGRIS",
	ListIndonesian: "INDONESIA",
	WordMany:       "ADA BEBERAPA KATA BERAWALAN %s, KETIK SATU HURUF LAGI",
	WordUnknown:    "KATA ITU TIDAK ADA DI DAFTAR",
	WordOther:      "KATA ITU ADA DI DAFTAR LAIN, %s. CTRL+L MENGGANTI DAFTAR",

	// Connecting.
	ConnectTitle:  "MEMBUKA SALURAN",
	StepKeys:      "MENYIAPKAN KUNCI",
	StepContact:   "MENGHUBUNGI SERVER TITIK TEMU",
	StepWait:      "MENUNGGU LAWAN BICARA",
	StepPath:      "JALUR LANGSUNG",
	StepHandshake: "TUKAR KUNCI X25519 + ML-KEM-768",
	MarkOK:        "[ OK ]",
	MarkFail:      "[GAGAL]",

	// The chat.
	Placeholder:    "pesan, atau /bantuan",
	Welcome:        "Hanya kalian berdua di sini. Tidak ada yang disimpan. Ketik /bantuan untuk daftar perintah.",
	ChannelOpen:    "SALURAN TERBUKA",
	Lanes:          "JALUR %d",
	Seal:           "SEGEL",
	SealSame:       "SEGEL INI SAMA DI KEDUA SISI",
	LabelYou:       "KAMU",
	LabelThem:      "DIA",
	Scroll:         "PGUP PGDN GULIR",
	Burning:        "MEMBAKAR",
	BurnAsk:        "TEKAN CTRL+C SEKALI LAGI UNTUK MEMBAKAR SALURAN DAN KELUAR",
	Older:          "PESAN LAMA. PGDN KE PESAN TERBARU",
	Opened:         "Dibuka di browser: %s",
	Saved:          "Disimpan ke %s. File ini tetap ada setelah chat berakhir.",
	StateReceiving: "MENERIMA",
	StateSending:   "MENGIRIM",
	StateSent:      "TERKIRIM",
	StateReady:     "SIAP",
	StateFailed:    "GAGAL",
	StateByYou:     "DIBATALKAN OLEH KAMU",
	StateByThem:    "DIBATALKAN LAWAN BICARA",

	// How the two sides are connected.
	PathDirect: "langsung",
	PathNAT:    "langsung, lewat NAT",
	PathNoNAT:  "langsung, tanpa NAT",
	PathSame:   "langsung, jaringan yang sama",

	// The end.
	EndTitle: "SALURAN DITUTUP",
	EndYou:   "KAMU MEMBAKAR SALURAN",
	EndThem:  "LAWAN BICARA MEMBAKAR SALURAN",
	EndLost:  "SAMBUNGAN TERPUTUS",
	EndWiped: "Semua kunci sudah dihapus. SafeComms tidak menyimpan apa pun.",
	EndSaved: "File yang kamu simpan dengan /simpan tetap ada di tempatnya.",

	// Received files in the browser.
	PageDownload: "Unduh",
	PageNote:     "Dari memori. Hilang saat chat berakhir.",

	// Chat commands. Help has one command per line.
	Help: `/kirim <file>             kirim gambar, video, atau file lain
/buka <nomor>             buka tautan atau file yang diterima di browser
/simpan <nomor> [tujuan]  simpan file yang diterima ke komputer ini
/batal [nomor]            hentikan file yang sedang berjalan, dari siapa pun
/bakar                    akhiri chat di kedua sisi
/bantuan                  tampilkan daftar ini`,
	SayFile:    "sebutkan filenya: /kirim <file>. File juga bisa diseret ke jendela ini",
	SayNumber:  "sebutkan nomornya: /%s 1",
	NoCommand:  "tidak ada perintah /%s. Ketik /bantuan untuk daftarnya",
	NoItem:     "tidak ada apa pun dengan nomor %d",
	OwnFile:    "%s adalah file kamu sendiri",
	Arriving:   "%s masih dalam perjalanan, tunggu sampai SIAP",
	NotArrived: "%s tidak sampai",
	NoneMoving: "tidak ada file yang sedang berjalan",
	ManyMoving: "ada %d file yang sedang berjalan, sebutkan yang mana: %s",
	Or:         " atau ",
	NotAFile:   "nomor %d adalah tautan, bukan file",
	NotMoving:  "%s tidak sedang berjalan",

	// The line mode, --plain. The words in brackets in front are never translated.
	PlainType:       "ketik 16 kata lalu tekan Enter",
	PlainKeys:       "menyiapkan kunci",
	PlainContact:    "menghubungi server titik temu",
	PlainWait:       "menunggu lawan bicara %d detik",
	PlainPaired:     "lawan bicara sudah datang",
	PlainConnecting: "menyambungkan",
	PlainHandshake:  "bertukar kunci",
	Stopped:         "dihentikan",
	ByYou:           "oleh kamu",
	ByThem:          "oleh lawan bicara",
	PlainEndYou:     "kamu membakar saluran",
	PlainEndThem:    "lawan bicara membakar saluran",
	PlainLost:       "sambungan terputus: %s",

	// The command line.
	Usage: `SafeComms: chat langsung terenkripsi untuk dua orang yang tahu 16 kata yang sama.

  safecomms                 buka chat
  safecomms doctor          periksa komputer dan jaringan ini
  safecomms update          pasang versi terbaru sekarang
  safecomms version         tampilkan versi
  safecomms help            tampilkan teks ini

Pilihan
  --server <url>            server titik temu lain (atau SAFECOMMS_SERVER)
  --stun <host:port>        server STUN lain, boleh lebih dari satu
  --lang <id atau en>       Bahasa Indonesia atau English (atau SAFECOMMS_LANG)
  --no-preview              jangan gambar foto yang diterima di terminal
  --ascii                   pakai karakter ASCII saja
  --plain                   baris demi baris, tanpa layar penuh
                            ("safecomms --plain new" mencetak 16 kata baru)
  --lanes <0..4>            sambungan tambahan agar file lebih cepat (4)
  --no-update               jangan cari versi baru saat mulai
                            (atau SAFECOMMS_NO_UPDATE=1)
  --show-address            doctor menampilkan alamat publik lengkap

Di dalam chat`,
	SeeHelp:     "%s. Lihat: safecomms help",
	FlagUnknown: "pilihan %s tidak dikenal",
	FlagEmpty:   "pilihan %s butuh isi",
	FlagLanes:   "--lanes hanya menerima angka 0 sampai %d",
	FlagLang:    "--lang hanya menerima id atau en",
	NoOwnFile:   "Program ini tidak menemukan filenya sendiri: %s",
	NotCommand:  "Itu bukan perintah. Jangan pernah menulis 16 kata di baris perintah: jalankan safecomms, lalu ketik di sana. Lihat: safecomms help",
	NoTerminal:  "Terminal ini tidak bisa menampilkan layar penuh. Pakai terminal lain, atau: safecomms --plain",
	NoScreen:    "Layar tidak bisa ditampilkan: %s",

	// Updates.
	UpdateDev:     "Ini SafeComms %s, bukan versi rilis. Versi ini tidak memperbarui diri.",
	UpdateNoLook:  "Versi terbaru tidak bisa diperiksa: %s.",
	UpdateNewest:  "SafeComms %s sudah versi terbaru.",
	UpdateDone:    "SafeComms %s sudah terpasang.",
	UpdateFound:   "SafeComms %s tersedia, memperbarui dari %s...",
	UpdatePercent: "Mengunduh %d%%",
	UpdateFailed:  "gagal memperbarui ke %s: %s. Pasang ulang dengan perintah di https://safecomms.azvya.dev",

	// The checklist of safecomms doctor.
	DocOK:           "OK",
	DocWarn:         "AWAS",
	DocFail:         "GAGAL",
	DocThis:         "Ini SafeComms %s di %s/%s.",
	DocUpdateOff:    "Pemeriksaan versi baru dimatikan.",
	DocUpdateDev:    "Ini bukan versi rilis, jadi tidak memperbarui diri.",
	DocUpdateFail:   "Versi terbaru tidak bisa diperiksa (%s).",
	DocUpdateNew:    "SafeComms %s tersedia. Akan terpasang saat dibuka lagi, atau: safecomms update",
	DocUpdateGood:   "Ini versi terbaru.",
	DocNoTerminal:   "Keluarannya bukan terminal. Layar penuh butuh terminal, --plain tidak.",
	DocOldConsole:   "Konsol ini tidak mengenal kode tampilan. Pakai Windows Terminal, atau mulai dengan --plain.",
	DocTerminal:     "Terminal ini bisa menampilkan layar penuh.",
	DocUTF8:         "Terminal ini memakai UTF-8.",
	DocNoUTF8:       "Pengaturan bahasanya bukan UTF-8, jadi garis digambar dengan ASCII. Ubah LANG ke bahasa UTF-8 untuk menggantinya.",
	DocColour24:     "Warna: 24 bit.",
	DocColour256:    "Warna: 256. Pratinjau gambar sedikit lebih kasar.",
	DocColour16:     "Warna: 16 atau tidak ada, jadi gambar tidak punya pratinjau di terminal. /buka tetap menampilkannya.",
	DocServerFail:   "%s (%s). Periksa koneksi internet, firewall, atau proxy kantor.",
	DocServer:       "%s menjawab. Tanggalnya %s.",
	DocSocketAdvice: "Mungkin firewall atau proxy memblokir WebSocket. Coba jaringan lain.",
	DocChannelFail:  "Saluran tidak bisa dibuka (%s). %s",
	DocChannelNone:  "Server titik temu tidak memberi saluran. %s",
	DocChannel:      "Server titik temu membuka saluran.",
	DocNoUDP:        "UDP tidak bisa dipakai di komputer ini (%s). Sambungan langsung membutuhkannya.",
	DocNoSTUN:       "Tidak ada server STUN, jadi hanya sambungan di dalam satu jaringan yang bisa.",
	DocUDPFail:      "UDP tidak sampai ke %s. Sambungan langsung tidak akan bisa di sini: coba jaringan lain atau hotspot ponsel, atau matikan VPN.",
	DocUDP:          "UDP berfungsi. Alamat publiknya %s: %s.",
	DocOwnAddress:   "milik komputer ini sendiri, tanpa NAT",
	DocNATAddress:   "milik router (NAT)",
	DocNATUnknown:   "Jenis NAT tidak bisa diuji karena port STUN kedua tidak menjawab.",
	DocNATGood:      "Router memakai satu port publik, sambungan langsung seharusnya bisa.",
	DocNATStrict:    "NAT ketat: sambungan langsung hanya bisa kalau jaringan lawan bicara terbuka. Coba jaringan lain atau hotspot.",
	DocNoProxy:      "Tidak ada proxy.",
	DocProxy:        "Ada proxy (%s). Dipakai untuk menghubungi server titik temu, tidak pernah untuk sambungan langsung.",

	// Errors. They start in lower case and have no full stop. errors.go says which is which.
	ErrWordUnknown:       "kata ke-%d, %q, tidak ada di daftar kata",
	ErrWordMixed:         "kata ke-%d, %q, tidak ada di daftar %s seperti yang lain, ke-16 kata harus dari satu daftar",
	ErrWordCount:         "frasa sandi terdiri dari %d kata, yang ini %d kata",
	ListInTextEnglish:    "bahasa Inggris",
	ListInTextIndonesian: "bahasa Indonesia",
	ErrTimeout:           "lawan bicara tidak datang tepat waktu",
	ErrFull:              "sudah ada dua orang di saluran ini",
	ErrLeft:              "lawan bicara pergi sebelum tersambung",
	ErrDone:              "server titik temu menutup saluran karena terlalu lama menyambung",
	ErrProtocol:          "server titik temu menolak kiriman, mungkin versi kedua program berbeda",
	ErrServer:            "server titik temu tidak bisa dihubungi",
	ErrServerBroke:       "koneksinya terputus",
	ErrServerStrange:     "yang menjawab di alamat ini bukan server SafeComms",
	ErrServerStatus:      "jawabannya %s",
	ErrServerAddress:     "alamat server %q harus diawali https:// atau http://",
	ErrBigFrame:          "tawaran koneksi terlalu besar untuk dikirim",
	ErrNoPath:            "tidak ada jalur langsung ke lawan bicara",
	ErrLinkClosed:        "sambungan sudah ditutup",
	ErrNetwork:           "jaringan komputer ini tidak bisa dipakai: %s",
	ErrOffer:             "lawan bicara mengirim tawaran koneksi yang tidak dimengerti program ini: %s",
	ErrTamper:            "kata salah atau ada yang mengganggu",
	ErrHandshake:         "lawan bicara menghentikan pertukaran kunci, mungkin katanya berbeda atau ada yang mengganggu",
	ErrByYou:             "kamu membatalkannya",
	ErrByThem:            "lawan bicara membatalkannya",
	ErrChanged:           "file berubah atau tidak bisa dibaca",
	ErrOverLimit:         "lebih besar dari %s",
	ErrMemory:            "file di sesi ini akan memakan lebih dari %s memori",
	ErrExtraData:         "data yang datang lebih banyak dari yang ditawarkan",
	ErrDamaged:           "sampai dalam keadaan rusak",
	ErrLaneBroken:        "salah satu sambungan terputus",
	ErrSilent:            "terlalu lama tidak ada kabar dari lawan bicara",
	ErrBroken:            "koneksi ke lawan bicara terputus",
	ErrBadRecord:         "lawan bicara mengirim sesuatu yang melanggar protokol",
	ErrEnded:             "saluran sudah ditutup",
	ErrNotText:           "pesan ini bukan teks yang sah",
	ErrLongText:          "pesan ini terlalu panjang: %d byte, batasnya %d",
	ErrNoFile:            "tidak ada file di %s",
	ErrNotFile:           "%s bukan file",
	ErrTooBig:            "%s terlalu besar: %s, batasnya %s",
	ErrUnreadable:        "%s tidak bisa dibaca",
	ErrNoVersion:         "halaman rilis tidak memberi nomor versi",
	ErrNoAnswer:          "tidak ada jawaban tepat waktu",
	ErrNotVersion:        "itu bukan nomor versi",
	ErrBigDownload:       "unduhannya terlalu besar",
	ErrWrite:             "file baru tidak bisa ditulis",
	ErrExecutable:        "file baru tidak bisa dijadikan program",
	ErrChecksum:          "checksum tidak cocok",
	ErrNoChecksum:        "rilis ini tidak punya checksum untuk komputer ini",
	ErrRedirects:         "terlalu banyak pengalihan",
	ErrLeavesHTTPS:       "unduhannya keluar dari HTTPS",
	ErrReplace:           "file program tidak bisa diganti",
	ErrUpdateStatus:      "server menjawab %d",
	ErrFolder:            "%s tidak bisa ditulisi",
	ErrSave:              "file tidak bisa disimpan: %s",
	ErrNames:             "terlalu banyak file dengan nama ini",
	ErrNotWeb:            "hanya alamat http dan https yang bisa dibuka",
	ErrBrowser:           "browser tidak bisa dijalankan, buka sendiri alamat ini: %s",
	ErrViewer:            "penampil file tidak bisa dimulai: %s",
	ErrNoHost:            "nama %s tidak ditemukan",
	ErrPermission:        "tidak ada izin",
	ErrNoFolder:          "file atau folder itu tidak ada",

	// Advice for a failed start.
	HintTimeout:  "Kalian berdua harus menekan Enter dalam 30 detik yang sama, dengan 16 kata yang persis sama.",
	HintLeft:     "Sepakati waktunya, lalu coba lagi bersama. Pastikan katanya sama.",
	HintNoPath:   "Salah satu jaringan memblokir sambungan langsung. Coba jaringan lain atau hotspot ponsel, atau matikan VPN.",
	HintTamper:   "Cocokkan ke-16 kata. Kalau sudah sama, buat kata baru dan sampaikan dengan cara lain.",
	HintFull:     "Kalau itu bukan kalian berdua, ada orang lain yang tahu katanya. Buat kata baru.",
	HintServer:   "Periksa koneksi internet, lalu jalankan: safecomms doctor",
	HintProtocol: "Pasang versi terbaru di kedua sisi.",
}
