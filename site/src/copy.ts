// Every sentence of the site, per slot, in both languages. Text between backticks becomes code.
// Commands and exact error messages are not here: they live in releases.ts and help.ts and are never translated.
// The two languages must keep the same keys and list lengths; the tests check it.

/** The words on the page's banners and in the drawn program. The drawn program runs in English, so these are the same in both languages. */
export const FIXED = {
    banner: "SAFECOMMS // TWO PARTIES ONLY // NO RECORD",
    file: "FILE SC",
    words: "harbor velvet onion drift orbit canvas lemon ladder marble engine river pepper anchor lunar garden meadow".split(
        " ",
    ),
    seal: "copper winter ticket jungle",
    terminal: {
        title: "16 words",
        meet: "seconds to meet",
        waiting: "Waiting for the other side",
        open: "CHANNEL OPEN",
        keys: "X25519 + ML-KEM-768",
        seal: "seal",
        you: "you",
        them: "them",
        file: "[1] photo",
        burn: "/burn",
        over: "Session burned.",
        kept: "Nothing was kept.",
    },
};

const id = {
    pages: {
        home: {
            title: "SafeComms, chat terminal buat dua orang tanpa riwayat",
            description:
                "Chat command line buat dua orang. Ketik 16 kata yang sama, nyambung langsung antar komputer, dan nggak ada riwayat yang disimpan. Gratis, open source.",
        },
        help: {
            title: "Bantuan SafeComms buat Windows, macOS, dan Linux",
            description:
                "Pesan error SafeComms lengkap dengan penyebab dan perintah buat beresinnya. Dari irm nggak dikenal, SmartScreen, sampai koneksi yang nggak nyambung.",
        },
        security: {
            title: "Cara SafeComms ngamanin obrolan lu",
            description:
                "Alur 16 kata jadi kunci, X25519 dan ML-KEM-768, plus apa yang dilihat server perkenalan. Semua batasnya ditulis terang, termasuk belum ada audit.",
        },
        lost: {
            title: "Halaman nggak ada | SafeComms",
            description: "Alamat ini nggak ada di SafeComms.",
        },
    },
    nav: { home: "Beranda", help: "Bantuan", security: "Keamanan" },
    skip: "Langsung ke isi",
    menu: "Menu",
    language: "Bahasa",
    copy: "Salin",
    copied: "Tersalin",
    copyFailed: "Blok sendiri",
    hero: {
        h1: ["Ngobrol berdua.", "Nggak ada arsipnya."],
        lead: "SafeComms itu chat command line khusus dua orang. Lu berdua ketik 16 kata yang sama, terus pesan jalan langsung dari komputer lu ke komputer dia.",
        free: "Gratis, open source, lisensi MIT.",
        label: { windows: "Windows PowerShell", unix: "macOS dan Linux" },
        others: "Pakai cmd atau OS lain",
    },
    demo: {
        label: "Contoh sesi SafeComms di dua layar",
        note: "Ini cuma contoh. Jangan pakai 16 kata di layar ini.",
        pause: "Jeda",
        play: "Putar",
        you: "Layar lu",
        them: "Layar dia",
        messages: [
            "udah masuk?",
            "udah. seal gw copper winter ticket jungle",
            "sama",
            "kuncinya yang mana?",
            "yang paling kiri",
        ],
        photo: "kunci.jpg",
        photoAlt: "Pratinjau foto balok warna, tiga kunci di atas meja",
        wire: {
            title: "Yang dilihat server",
            channel: "Nama kanal",
            addresses: "Alamat IP",
            frames: "Paket perkenalan",
            sealed: "2 paket, tersegel",
            chat: "Isi chat",
            hidden: "Nggak lewat sini",
            status: "Status",
            closed: "Koneksi udah lepas",
        },
    },
    install: {
        title: "Pasang pakai satu baris",
        lead: "Tempel di terminal lu, terus Enter. Nggak butuh akses admin. Skripnya ngecek SHA-256 dulu sebelum masang apa pun.",
        tabs: { powershell: "PowerShell", cmd: "cmd", unix: "macOS dan Linux" },
        where: {
            powershell: "Buat PowerShell bawaan Windows, PowerShell 7, atau Windows Terminal.",
            cmd: "Buat Command Prompt. Barisnya emang panjang, salin semuanya aja.",
            unix: "Masang ke `~/.local/bin`. Butuh curl atau wget.",
        },
        next: "Habis itu, jalanin",
        onceTitle: "Coba sekali tanpa masang",
        once: "Jalan di cmd dan PowerShell. Cuma satu file, tinggal hapus kalau udah kelar.",
        trouble: "Ketemu pesan error? Cek halaman bantuan",
    },
    session: {
        title: "Satu sesi, dari awal sampai hilang",
        language: "Programnya jalan pakai bahasa Indonesia dan Inggris. Pencet `L` di layar awal buat ganti.",
        steps: [
            [
                "Bikin 16 kata",
                "Salah satu dari kalian buka `safecomms` dan bikin 16 kata baru. Katanya dipilih acak dari daftar 2048 kata.",
            ],
            [
                "Kasih ke orangnya",
                "Sebutin langsung pas ketemu, atau lewat telepon. Jangan kirim lewat chat atau email. Kata yang sama diketik di dua komputer.",
            ],
            [
                "Enter bareng",
                "Kalian berdua pencet Enter di 30 detik yang sama. Kalau yang satu nggak muncul, SafeComms nutup sendiri.",
            ],
            [
                "Ngobrol",
                "Di dua layar muncul empat kata seal yang sama. Bacain aja ke satu sama lain kalau mau ngecek sekali lagi.",
            ],
            [
                "Bakar",
                "Ketik `/bakar` buat nutup sesi di dua sisi barengan. Layar dan scrollback ikut dibersihin pas keluar.",
            ],
        ],
        window: "detik buat ketemu",
    },
    send: {
        title: "Kirim teks, foto, video, atau file apa aja",
        lead: "Batas satu file 256 MiB. Foto langsung tampil sebagai pratinjau di terminal, dan link bisa diklik kalau terminal lu mendukung.",
        moving: [
            "File jalan lewat sampai empat koneksi langsung tambahan sekaligus, jadi lebih cepat buat file gede di jaringan lambat atau yang sering kehilangan paket. Chat punya koneksi sendiri, jadi pesan tetap langsung nyampe.",
            "Ketik `/batal` plus nomor filenya buat batalin pengiriman yang lagi jalan. Di dua sisi langsung berhenti, obrolannya tetap kebuka.",
        ],
        inside: "Di dalam chat",
        outside: "Dari terminal",
        chat: {
            send: "Kirim file.",
            cancel: "Berhentiin file yang lagi dikirim atau diterima.",
            open: "Buka link nomor itu, atau tampilkan foto dan videonya di browser langsung dari memori.",
            save: "Simpan file ke disk. Cuma perintah ini yang nulis ke disk dari dalam chat.",
            burn: "Tutup sesi di dua sisi barengan.",
            help: "Lihat daftar perintah.",
        },
        names: "Nama Inggrisnya tertulis di bawah tiap perintah. Dua-duanya jalan, mau bahasa layar lu apa pun.",
        shell: [
            ["safecomms", "Mulai."],
            ["safecomms doctor", "Cek apakah komputer dan jaringan lu siap."],
            ["safecomms version", "Lihat versi."],
            ["safecomms update", "Update sekarang. SafeComms juga ngecek sendiri tiap mulai."],
            ["safecomms --plain", "Jalan tanpa tampilan layar penuh."],
        ],
    },
    record: {
        title: "Siapa bisa lihat apa",
        lead: "Ini isi satu sesi. Pilih siapa yang lihat, nanti bagian yang emang nggak bisa diaksesnya langsung ketutup.",
        pick: "Dilihat oleh",
        hidden: "tertutup",
        readers: {
            two: [
                "Kalian berdua",
                "Kalian lihat semuanya, termasuk alamat IP satu sama lain, karena koneksinya langsung.",
            ],
            server: [
                "Server perkenalan",
                "Tugasnya cuma ngenalin dua komputer. Server tahu dua alamat IP dan nama kanal yang ganti tiap hari. Nggak ada yang disimpan atau dicatat.",
            ],
            finder: [
                "Yang nemu 16 kata besok",
                "Kunci sesi selalu dibikin baru lalu dihapus. Kata yang bocor belakangan nggak bisa dipakai buka sesi yang udah lewat.",
            ],
        },
        rows: {
            words: "16 kata",
            channel: "Nama kanal hari itu",
            addresses: "Alamat IP",
            seal: "Kata seal",
            messages: "Pesan",
            file: "File",
        },
        file: "kunci.jpg, 2.1 MB",
    },
    keys: {
        title: "Yang ngamanin isinya",
        items: [
            ["Argon2id", "Ngubah 16 kata acak jadi kunci. 16 kata itu setara 176 bit."],
            [
                "X25519 + ML-KEM-768",
                "Dua pertukaran kunci yang jalan bareng di tiap sesi. ML-KEM-768 itu standar pascakuantum FIPS 203.",
            ],
            ["ChaCha20-Poly1305", "Ngenkripsi tiap pesan dan file. Kuncinya maju setiap habis satu pesan."],
            [
                "Tanpa riwayat",
                "Nggak ada akun, nomor telepon, file konfigurasi, log, atau telemetri. Yang ditulis ke disk cuma file yang lu simpan pakai `/simpan`, sama file programnya sendiri pas update.",
            ],
        ],
        more: "Baca rancangan lengkapnya",
    },
    limits: {
        title: "Batasnya, apa adanya",
        stamp: "Dibuka penuh",
        items: [
            [
                "Belum diaudit pihak luar",
                "Belum ada auditor luar yang meriksa keamanannya. Kode dan protokolnya terbuka buat lu baca sendiri.",
            ],
            [
                "Alamat IP saling kelihatan",
                "Koneksinya langsung antar komputer, jadi masing-masing lihat alamat IP lawannya. Server perkenalan juga lihat dua alamat itu.",
            ],
            [
                "Nggak semua jaringan bisa",
                "SafeComms nggak punya relay. NAT ketat, sebagian operator seluler, dan kantor yang blokir UDP bisa bikin koneksi gagal.",
            ],
            [
                "Komputernya harus aman",
                "Kalau komputer lu udah disusupi, atau ada yang ngintip layar, enkripsi apa pun nggak bakal nolong.",
            ],
            [
                "Ada satu jejak dari `/buka`",
                "Buka file pakai `/buka` ninggalin alamat `127.0.0.1` yang udah mati di riwayat browser lu. Kalau buka link, browser nyatet situsnya kayak biasa.",
            ],
        ],
        more: "Buka halaman keamanan",
    },
    close: {
        title: "Siapin satu teman dan 16 kata.",
        body: "Belum nyambung juga? Jalanin `safecomms doctor`, terus cocokin pesannya di halaman bantuan.",
        install: "Pasang SafeComms",
        help: "Buka bantuan",
    },
    help: {
        title: "Bantuan",
        lead: "Cari pesan error yang muncul di layar lu. Tiap bagian ada penyebab sama cara beresinnya. Windows gw taruh di atas.",
        contents: "Daftar isi",
        cause: "Kenapa",
        fix: "Beresin",
        says: "Yang muncul di layar",
        doctor: {
            title: "Mulai dari safecomms doctor",
            body: "Perintah ini ngecek komputer dan jaringan lu tanpa buka chat. Jalanin di dua sisi, terus bandingin hasilnya.",
            checks: [
                ["Terminal", "Apakah layar lu bisa nampilin warna, garis, dan gambar."],
                ["HTTPS", "Apakah server perkenalan bisa dihubungi."],
                ["WebSocket", "Apakah koneksi ke kanal perkenalan nggak kepotong di jalan."],
                ["UDP dan STUN", "Apakah jaringan lu ngebolehin paket yang dipakai koneksi langsung."],
                ["Jenis NAT", "Seberapa gede peluang dua komputer bisa ketemu langsung."],
                ["Proxy", "Apakah komputer lu pakai proxy."],
            ],
        },
        groups: {
            install: "Pasang di Windows",
            screen: "Tampilan di Windows",
            language: "Bahasa",
            connect: "Nyambung ke orangnya",
            files: "Kirim dan terima file",
            updates: "Update",
            remove: "Hapus dari Windows",
            mac: "macOS",
            linux: "Linux",
        },
        items: {
            irm: {
                title: "`irm` nggak dikenal",
                cause: "Lu nempel baris PowerShell di cmd, sedangkan cmd nggak punya `irm`.",
                fix: "Pakai baris khusus cmd ini.",
            },
            curl: {
                title: "`curl` di PowerShell minta hal aneh",
                cause: "Di Windows PowerShell 5.1, `curl` itu alias buat Invoke-WebRequest.",
                fix: "Tulis lengkap `curl.exe`, pakai akhirannya.",
            },
            scripts: {
                title: "Skrip diblokir di komputer ini",
                cause: "Windows nahan file skrip sesuai aturan bawaannya.",
                fix: "Perintah cmd di situs ini udah bawa `-ExecutionPolicy Bypass` buat sekali jalan aja. Baris `irm | iex` nggak kena aturan ini. Salin ulang salah satunya dari beranda.",
            },
            tls: {
                title: "Saluran aman gagal dibuat",
                cause: "Windows 10 versi lama belum aktifin TLS 1.2 di PowerShell.",
                fix: "Nyalain dulu buat jendela ini, terus jalanin ulang baris pasangnya.",
            },
            path: {
                title: "`safecomms` nggak dikenal setelah dipasang",
                cause: "Terminal yang udah kebuka sebelum masang belum baca folder barunya.",
                fix: "Buka jendela terminal baru, atau panggil langsung filenya.",
            },
            smartscreen: {
                title: "Layar biru dari SmartScreen",
                cause: "Windows nahan file dari browser yang belum sering diunduh.",
                fix: "Klik More info lalu Run anyway, atau pasang pakai perintah dari beranda. Buat ngecek sendiri, cocokin hasil perintah ini sama `checksums.txt` di halaman rilis.",
            },
            antivirus: {
                title: "Antivirus ngarantina SafeComms",
                cause: "SafeComms masih baru dan belum punya tanda tangan kode, jadi sebagian antivirus curiga.",
                fix: "Cocokin dulu hash filenya sama `checksums.txt` di halaman rilis. Kalau cocok, pulihin dan izinin filenya.",
            },
            squares: {
                title: "Garis jadi kotak atau tanda tanya, warna aneh",
                cause: "cmd lama nggak bisa nampilin semua karakter garis dan warna yang dipakai SafeComms.",
                fix: "Pindah ke Windows Terminal. Kalau nggak ada, ganti code page atau jalanin tampilan ASCII.",
            },
            paste: {
                title: "16 kata nggak mau ditempel",
                cause: "Shortcut tempel beda di tiap terminal.",
                fix: "Pakai Ctrl+V di Windows Terminal, atau klik kanan di cmd lama.",
            },
            preview: {
                title: "Gambar cuma kelihatan kotak-kotak",
                cause: "Pratinjau di terminal disusun dari balok warna, jadi detailnya emang terbatas.",
                fix: "Ketik `/buka` sama nomor gambarnya buat lihat di browser. Kalau nggak mau pratinjau sama sekali, matiin pas mulai.",
            },
            changeLanguage: {
                title: "Ganti bahasa SafeComms",
                cause: "SafeComms ngikutin bahasa sistem lu. Pilihannya sengaja nggak disimpan karena memang nggak ada file pengaturan.",
                fix: "Pencet `L` di layar awal, atau jalanin baris pertama ini. Baris lainnya berlaku selama jendela terminal lu kebuka. Kalau mau bahasa Inggris, ganti `id` jadi `en`.",
            },
            nobody: {
                title: "Nutup sendiri setelah 30 detik",
                cause: "Temen lu nggak masuk di 30 detik yang sama, atau ada kata yang beda jadi kalian nunggu di kanal yang beda.",
                fix: "Telepon dia, hitung mundur, terus pencet Enter bareng. Pastiin semua 16 katanya sama persis.",
            },
            words: {
                title: "Kata salah atau ada yang ngutak-atik",
                cause: "Kunci dari dua sisi nggak cocok, biasanya gara-gara satu kata beda.",
                fix: "Bikin 16 kata baru dan ulang dari awal.",
            },
            oldWords: {
                title: "16 kata gw ditolak di sisi sana",
                cause: "Kata bahasa Indonesia butuh versi 0.3.0 ke atas di dua sisi. Versi sebelumnya cuma kenal daftar bahasa Inggris.",
                fix: "Cek versinya di dua sisi pakai perintah ini. Kalau ada yang masih di bawah 0.3.0, jalanin `safecomms update` di sana. Buat versi 0.1.0, jalanin ulang baris pasangnya.",
            },
            mixedWords: {
                title: "Kata dari dua daftar kecampur",
                cause: "Semua 16 kata harus dari daftar yang sama, Indonesia atau Inggris.",
                fix: "Bikin 16 kata baru, terus ketik sama persis di dua sisi. Bahasa layar kalian masing-masing boleh beda.",
            },
            direct: {
                title: "Nggak ada jalur langsung",
                cause: "Salah satu jaringan blokir koneksi langsung, misalnya NAT ketat, operator seluler, kantor, atau VPN.",
                fix: "Matiin VPN dulu. Coba Wi-Fi rumah atau hotspot HP di salah satu sisi, lalu cek pakai doctor. SafeComms sengaja nggak punya relay.",
            },
            firewall: {
                title: "Windows Firewall minta izin",
                cause: "SafeComms ngirim paket UDP keluar buat buka koneksi langsung. Izin ini ngebantu paket balasannya masuk.",
                fix: "Pilih Allow buat jaringan private dan public.",
            },
            proxy: {
                title: "Komputer kantor pakai proxy",
                cause: "SafeComms perlu tahu alamat proxy lu supaya bisa nyampe ke server perkenalan.",
                fix: "Isi alamat proxy di jendela yang sama, baru jalanin SafeComms. Koneksi langsungnya tetap butuh UDP.",
            },
            slow: {
                title: "Kirim file kerasa lambat",
                cause: "File dikirim langsung antar dua komputer, jadi kecepatannya mentok di upload sisi yang paling lambat.",
                fix: "Mulai versi 0.2.0, file dikirim lewat beberapa koneksi sekaligus. Cek pakai perintah ini di dua sisi, pastiin dua-duanya udah 0.2.0 atau lebih baru.",
            },
            arriving: {
                title: "File belum bisa dibuka atau disimpan",
                cause: "Filenya masih jalan, belum nyampe semua.",
                fix: "Tunggu sampai statusnya READY, terus jalanin lagi `/buka` atau `/simpan`. Kalau batal, ketik `/batal` plus nomor filenya.",
            },
            oldVersion: {
                title: "Gw pakai 0.1.0 dan nggak update sendiri",
                cause: "Versi 0.1.0 belum bisa update sendiri.",
                fix: "Tutup SafeComms, terus jalanin baris pasangnya sekali lagi. Mulai 0.2.0, dia udah bisa update sendiri tiap mulai.",
            },
            updateFailed: {
                title: "Update gagal",
                cause: "Folder programnya nggak bisa ditulis, atau koneksi ke GitHub lagi bermasalah.",
                fix: "SafeComms tetap jalan pakai versi lama. Kalau mau update, jalanin aja baris pasangnya sekali lagi.",
            },
            updateOff: {
                title: "Matiin update otomatis",
                cause: "Tiap mulai, SafeComms ngecek versi baru ke GitHub. Kalau ada, filenya langsung diganti terus mulai ulang.",
                fix: "Pakai `--no-update` buat sekali jalan, atau set variabel ini biar berlaku selama jendela terminal lu kebuka. Kalau mau update manual, jalanin `safecomms update`.",
            },
            oldFile: {
                title: "Ada file `safecomms.exe.old` di sebelah programnya",
                cause: "Itu sisa versi lama yang masih jalan pas update tadi.",
                fix: "Biarin aja. SafeComms bakal hapus otomatis pas lu buka lagi.",
            },
            windowsRemove: {
                title: "Hapus SafeComms",
                cause: "SafeComms cuma punya satu folder dan satu entri PATH. Nggak ada sisa lain.",
                fix: "Baris pertama buat hapus foldernya, baris kedua buat bersihin entri PATH.",
            },
            macPath: {
                title: "`safecomms` nggak ketemu",
                cause: "Folder `~/.local/bin` belum masuk ke PATH lu.",
                fix: "Tambahin baris ini, terus buka terminal baru.",
            },
            macVerify: {
                title: "Pengembang nggak bisa diverifikasi",
                cause: "macOS nahan file yang diunduh lewat browser. Pasang lewat perintah nggak kena ini.",
                fix: "Lepas tanda karantinanya dari file yang lu unduh. Ganti `arm64` jadi `amd64` buat Mac Intel.",
            },
            macRemove: {
                title: "Hapus SafeComms",
                cause: "Cuma satu file. Nggak ada sisa lain.",
                fix: "Hapus filenya.",
            },
            linuxPath: {
                title: "`safecomms` nggak ketemu",
                cause: "Folder `~/.local/bin` belum masuk ke PATH lu.",
                fix: "Tambahin baris ini kalau lu pakai bash, terus buka terminal baru.",
            },
            linuxRemove: {
                title: "Hapus SafeComms",
                cause: "Cuma satu file. Nggak ada sisa lain.",
                fix: "Hapus filenya.",
            },
        },
        stillTitle: "Masih mentok?",
        still: "Buka issue di GitHub terus tempel pesan error yang muncul. Jangan pernah ikut nempel 16 kata lu.",
        report: "Buka issue",
        releases: "Halaman rilis",
    },
    security: {
        title: "Keamanan",
        lead: "Di halaman ini gw jelasin alur dari 16 kata pertama sampai sesi ditutup, plus batas-batasnya. Protokol lengkapnya ada di GitHub.",
        contents: "Daftar isi",
        words: {
            title: "Dari 16 kata jadi kunci",
            body: [
                "16 kata dipilih acak dari daftar 2048 kata. Hasilnya 176 bit, jauh di luar hitungan buat ditebak satu per satu. Ada dua daftar, Indonesia dan Inggris, yang sama-sama 2048 kata dan sama kuatnya.",
                "Argon2id ngolah kata itu di komputer lu dengan memori 64 MiB. Dari situ, HKDF nurunin tiga kunci terpisah buat nama kanal, buat nyegel perkenalan, dan buat dicampur ke kunci sesi.",
                "Kata-kata itu nggak pernah dikirim ke luar, dan nggak diterima lewat argumen command line.",
            ],
        },
        server: {
            title: "Yang dilihat server perkenalan",
            body: [
                "Sebelum bisa nyambung langsung, dua komputer butuh alamat satu sama lain. Itu satu-satunya tugas server di `safecomms.azvya.dev`. Dia cuma nerusin beberapa paket tersegel, habis itu dilepas.",
                "Nama kanalnya dihitung dari kunci dan tanggal hari itu. Besok namanya udah ganti, dan nggak bisa dibalikin jadi 16 kata.",
            ],
            sees: "Kelihatan",
            seesItems: ["Dua alamat IP", "Nama kanal hari itu", "Beberapa paket perkenalan yang tersegel"],
            blind: "Nggak kelihatan",
            blindItems: ["16 kata lu", "Kunci apa pun", "Pesan, foto, dan file", "Isi paket perkenalan"],
            after: "Server nggak nyimpan dan nggak nyatat apa pun.",
        },
        flow: {
            title: "Urutan satu sesi",
            body: [
                "Server cuma muncul di awal. Begitu koneksi langsung kebuka, semua yang kalian kirim lewat jalur di antara dua komputer.",
            ],
            alt: "Diagram urutan sesi. Dua komputer masuk ke server perkenalan dengan nama kanal yang sama dalam 30 detik, bertukar paket tersegel lewat server, lalu melepas server dan bertukar kunci serta pesan secara langsung sampai sesi dibakar.",
            a: "Lu",
            server: "Server",
            b: "Dia",
            steps: {
                channel: "nama kanal",
                offer: "perkenalan tersegel",
                answer: "jawaban tersegel",
                gone: "server dilepas",
                keys: "X25519 + ML-KEM-768",
                seal: "empat kata seal",
                chat: "pesan dan file",
                burn: "/bakar",
                window: "30 detik",
                wiped: "kunci dihapus",
            },
        },
        handshake: {
            title: "Pertukaran kunci",
            body: [
                "Koneksinya pakai kanal data WebRTC, langsung dari komputer ke komputer. Di dalam jalur itu, SafeComms bikin kunci sendiri.",
                "Tiap sesi bikin pasangan kunci X25519 dan ML-KEM-768 yang baru, lalu digabung sama kunci dari 16 kata. ML-KEM-768 itu standar pascakuantum FIPS 203. Buat baca satu sesi, orang harus mecahin X25519 sekaligus ML-KEM-768.",
                "Pasangan kunci itu dihapus begitu sesi selesai. Jadi kalau 16 kata bocor belakangan, sesi yang udah lewat tetap nggak kebuka.",
                "Dari pertukaran yang sama keluar empat kata seal. Kalau yang tampil di dua layar cocok, kalian beneran nyambung satu sama lain. Bacainnya opsional.",
            ],
        },
        records: {
            title: "Kunci buat tiap pesan",
            body: [
                "Tiap pesan dan potongan file dienkripsi pakai ChaCha20-Poly1305. Masing-masing arah punya kunci dan hitungan sendiri.",
                "Setiap habis satu pesan, kuncinya maju dan kunci lamanya dihapus. Pesan yang diubah, diulang, atau ketukar urutannya nggak bakal kebuka, dan sesi langsung ditutup.",
                "Panjang teks dibulatkan ke kelipatan 256 byte sebelum dienkripsi.",
            ],
        },
        lanes: {
            title: "Jalur tambahan buat file",
            body: [
                "Mulai versi 0.2.0, file dikirim lewat sampai empat koneksi langsung tambahan sekaligus. Tiap jalur dibuka di dalam sesi yang udah terenkripsi dan punya kuncinya sendiri. Server perkenalan nggak ikut campur, dan tetap nggak ada relay.",
                "Chat tetap di koneksinya sendiri. Kalau jalur tambahannya nggak ada yang kebuka, file otomatis numpang di koneksi chat.",
            ],
        },
        memory: {
            title: "Memori dan disk",
            body: [
                "File yang diterima disimpan di memori. `/buka` nampilin file itu lewat `127.0.0.1`, alamat lokal yang cuma bisa diakses dari komputer lu sendiri.",
                "Cuma ada dua hal yang ditulis ke disk. `/simpan` nyimpan file ke lokasi pilihan lu, dan update ngganti file programnya sendiri. Nggak ada file konfigurasi, log, riwayat, atau telemetri. Layar sama scrollback dibersihin pas keluar.",
                "Teks dari lawan bicara dibersihin dari karakter kontrol sebelum muncul di terminal lu.",
            ],
        },
        updates: {
            title: "Update otomatis",
            body: [
                "Tiap kali mulai, SafeComms ngecek versi terbaru di halaman rilis GitHub. Kalau ada yang baru, filenya diunduh, SHA-256-nya dicocokin sama `checksums.txt`, terus file lama diganti dan SafeComms mulai ulang.",
                "Yang keluar cuma permintaan ke GitHub itu. GitHub lihat alamat IP lu, sama kayak pas lu ngunduh file biasa dari sana.",
                "Kalau mau dimatiin, pakai `safecomms --no-update` atau set `SAFECOMMS_NO_UPDATE=1`. Buat update manual, jalanin `safecomms update`.",
                "Update ini percaya sama rilis proyek di GitHub, persis kayak baris pasangnya. Program sama checksum-nya datang dari tempat yang sama, jadi kalau akun itu sampai diambil alih, versi berbahaya bisa lolos pengecekan.",
            ],
        },
        limits: { title: "Batasnya" },
        source: {
            title: "Baca sendiri",
            body: [
                "Kode program, situs ini, dan servernya ada di satu repositori. Dokumen protokolnya nyatat tiap kunci, label, dan ukuran.",
            ],
            protocol: "Protokol versi 1",
            code: "Kode sumber",
        },
    },
    lost: {
        title: "Halaman ini nggak ada di arsip",
        body: "Alamatnya mungkin salah ketik.",
        home: "Balik ke beranda",
    },
    foot: {
        line: "Chat command line buat dua orang. Gratis, lisensi MIT.",
        report: "Laporin masalah",
        releases: "Rilis",
        protocol: "Protokol",
        license: "Lisensi",
        by: "Dibuat Azvya",
    },
};

const en: typeof id = {
    pages: {
        home: {
            title: "SafeComms, a terminal chat for two with no history",
            description:
                "A command line chat for exactly two people. Type the same 16 words, connect straight between your computers, and leave no history. Free, open source.",
        },
        help: {
            title: "SafeComms help for Windows, macOS and Linux",
            description:
                "SafeComms error messages with their causes and the commands to fix them. Covers irm not recognized, SmartScreen, and links that fail to open.",
        },
        security: {
            title: "How SafeComms protects a conversation",
            description:
                "How 16 words turn into keys, how X25519 and ML-KEM-768 pair up, what the rendezvous server sees, and the limits, including no outside audit yet.",
        },
        lost: {
            title: "Page not found | SafeComms",
            description: "This address does not exist on SafeComms.",
        },
    },
    nav: { home: "Home", help: "Help", security: "Security" },
    skip: "Skip to content",
    menu: "Menu",
    language: "Language",
    copy: "Copy",
    copied: "Copied",
    copyFailed: "Select it",
    hero: {
        h1: ["Talk to one person.", "Leave no record."],
        lead: "SafeComms is a command line chat for exactly two people. Both sides type the same 16 words, and messages travel straight from one computer to the other.",
        free: "Free and open source, MIT licence.",
        label: { windows: "Windows PowerShell", unix: "macOS and Linux" },
        others: "Using cmd or another system",
    },
    demo: {
        label: "An example SafeComms session on two screens",
        note: "Illustration only. Never use the 16 words shown here.",
        pause: "Pause",
        play: "Play",
        you: "Your screen",
        them: "Their screen",
        messages: [
            "are you in?",
            "yes. my seal is copper winter ticket jungle",
            "matches here",
            "which key is it?",
            "the one on the left",
        ],
        photo: "keys.jpg",
        photoAlt: "Photo preview made of coloured blocks, three keys on a table",
        wire: {
            title: "What the server sees",
            channel: "Channel name",
            addresses: "IP addresses",
            frames: "Introductions",
            sealed: "2, sealed",
            chat: "Conversation",
            hidden: "Never passes through",
            status: "Status",
            closed: "Server let go",
        },
    },
    install: {
        title: "Install with one line",
        lead: "Paste it into your terminal and press Enter. No administrator rights required. The script checks SHA-256 before installing anything.",
        tabs: { powershell: "PowerShell", cmd: "cmd", unix: "macOS and Linux" },
        where: {
            powershell: "For Windows PowerShell, PowerShell 7 and Windows Terminal.",
            cmd: "For Command Prompt. The line is long, so copy all of it at once.",
            unix: "Installs to `~/.local/bin`. Needs curl or wget.",
        },
        next: "Then run",
        onceTitle: "Try it once without installing",
        once: "Works in cmd and PowerShell. It is one file, so delete it when you are done.",
        trouble: "Got an error? Check the help page",
    },
    session: {
        title: "One session, from first word to none",
        language: "The program runs in English and Indonesian. Press `L` on the home screen to switch.",
        steps: [
            [
                "Generate 16 words",
                "One of you opens `safecomms` and creates 16 new words, chosen at random from a list of 2048.",
            ],
            [
                "Share them directly",
                "Say them in person or on a call. Never send them in a chat app or email. Both sides type the same words.",
            ],
            [
                "Press Enter together",
                "Both press Enter within the same 30 seconds. If the other side does not arrive, SafeComms closes.",
            ],
            [
                "Talk",
                "Both screens show the same four seal words. Read them aloud if you want an extra check.",
            ],
            [
                "Burn",
                "Type `/burn` to end the session on both sides. The screen and scrollback are cleared on exit.",
            ],
        ],
        window: "seconds to meet",
    },
    send: {
        title: "Send text, photos, video or any file",
        lead: "Files can be up to 256 MiB. Photos preview right inside the terminal, and links are clickable where your terminal supports it.",
        moving: [
            "Files use up to four extra direct connections at once, so large ones go faster on slow or lossy links. Chat stays on its own connection, so messages still arrive right away while a file moves.",
            "Type `/cancel` and the file number to stop a transfer in progress. It stops on both sides at once, and the chat stays open.",
        ],
        inside: "Inside a chat",
        outside: "From the terminal",
        chat: {
            send: "Send a file.",
            cancel: "Stop a file you are sending or receiving.",
            open: "Open that link, or view the photo or video in your browser straight from memory.",
            save: "Save a file to disk. Inside a chat, it is the only command that writes to disk.",
            burn: "End the session on both sides.",
            help: "Show the command list.",
        },
        names: "Each command also has an Indonesian name, such as `/kirim` for `/send`. Both sets work in either language.",
        shell: [
            ["safecomms", "Start."],
            ["safecomms doctor", "Check your terminal and network."],
            ["safecomms version", "Show the version."],
            ["safecomms update", "Update now. SafeComms also checks on its own every time it starts."],
            ["safecomms --plain", "Run without the full screen interface."],
        ],
    },
    record: {
        title: "Who can see what",
        lead: "This is the record of one session. Choose a reader and anything they cannot read is covered.",
        pick: "Read by",
        hidden: "covered",
        readers: {
            two: [
                "The two of you",
                "You see everything, including each other's IP address, because the link is direct.",
            ],
            server: [
                "The rendezvous server",
                "It only introduces the two computers. It sees both IP addresses and a daily channel name, and stores or logs nothing.",
            ],
            finder: [
                "Someone who finds the 16 words later",
                "Session keys are generated fresh and wiped on close. Words that leak afterwards cannot open past sessions.",
            ],
        },
        rows: {
            words: "16 words",
            channel: "Channel name that day",
            addresses: "IP addresses",
            seal: "Seal words",
            messages: "Messages",
            file: "File",
        },
        file: "keys.jpg, 2.1 MB",
    },
    keys: {
        title: "How it protects the session",
        items: [
            [
                "Argon2id",
                "Turns the 16 words into a key on your machine. Sixteen random words give 176 bits.",
            ],
            [
                "X25519 + ML-KEM-768",
                "Two key exchanges run together in every session. ML-KEM-768 is the FIPS 203 post-quantum standard.",
            ],
            [
                "ChaCha20-Poly1305",
                "Encrypts each message and file chunk. The key advances after every message.",
            ],
            [
                "No history",
                "No account, phone number, config file, log or telemetry. The only disk writes are files you `/save` and the program replacing itself on update.",
            ],
        ],
        more: "Read the full design",
    },
    limits: {
        title: "The limits, plainly",
        stamp: "Disclosed",
        items: [
            [
                "No outside audit yet",
                "No outside party has audited the security. The code and protocol are open for anyone to read.",
            ],
            [
                "Both sides see IP addresses",
                "Because the link runs straight between two computers, each sees the other's IP address. The rendezvous server sees both as well.",
            ],
            [
                "Some networks cannot connect",
                "There is no relay. Strict NAT, some mobile carriers and office networks that block UDP can stop the link from opening.",
            ],
            [
                "Your computer has to be safe",
                "If a computer is compromised, or someone watches your screen, no encryption protects you.",
            ],
            [
                "`/open` leaves a trace",
                "Opening a file with `/open` leaves a dead `127.0.0.1` address in your browser history. Opening a link is recorded by your browser as usual.",
            ],
        ],
        more: "Open the security page",
    },
    close: {
        title: "Bring one person and 16 words.",
        body: "Still unable to connect? Run `safecomms doctor`, then match the message on the help page.",
        install: "Install SafeComms",
        help: "Open help",
    },
    help: {
        title: "Help",
        lead: "Find the message shown on your screen. Each entry gives the cause and the fix, with Windows first.",
        contents: "Contents",
        cause: "Why",
        fix: "Fix",
        says: "What the screen says",
        doctor: {
            title: "Start with safecomms doctor",
            body: "Checks your terminal and network without starting a chat. Run it on both sides and compare the output.",
            checks: [
                ["Terminal", "Whether your screen supports the colours, lines and images."],
                ["HTTPS", "Whether the rendezvous server is reachable."],
                ["WebSocket", "Whether the rendezvous connection stays open."],
                ["UDP and STUN", "Whether your network permits the packets a direct link needs."],
                ["NAT kind", "How likely the two computers are to reach each other directly."],
                ["Proxy", "Whether your computer is configured with a proxy."],
            ],
        },
        groups: {
            install: "Installing on Windows",
            screen: "Display on Windows",
            language: "Language",
            connect: "Connecting",
            files: "Sending and receiving files",
            updates: "Updates",
            remove: "Removing from Windows",
            mac: "macOS",
            linux: "Linux",
        },
        items: {
            irm: {
                title: "`irm` is not recognized",
                cause: "The PowerShell command was pasted into cmd, which does not have `irm`.",
                fix: "Use this cmd command instead.",
            },
            curl: {
                title: "`curl` in PowerShell behaves oddly",
                cause: "In Windows PowerShell 5.1, `curl` is an alias for Invoke-WebRequest.",
                fix: "Type `curl.exe` with the extension.",
            },
            scripts: {
                title: "Scripts are blocked on this computer",
                cause: "Windows blocks script files under its default execution policy.",
                fix: "The cmd line on this site already passes `-ExecutionPolicy Bypass` for that single run. The `irm | iex` line is unaffected. Copy either one again from the home page.",
            },
            tls: {
                title: "The secure channel could not be created",
                cause: "Older builds of Windows 10 leave TLS 1.2 off in PowerShell.",
                fix: "Enable it for this window, then run the install command again.",
            },
            path: {
                title: "`safecomms` is not recognized after installing",
                cause: "A terminal window that was already open does not have the new folder in PATH yet.",
                fix: "Open a new terminal window, or call the executable directly.",
            },
            smartscreen: {
                title: "A blue SmartScreen prompt",
                cause: "Windows slows down browser downloads it has not seen often.",
                fix: "Select More info, then Run anyway, or install with the command from the home page. To verify the file yourself, compare this output with `checksums.txt` on the releases page.",
            },
            antivirus: {
                title: "Antivirus quarantined SafeComms",
                cause: "SafeComms is new and not code signed yet, so some antivirus tools flag it.",
                fix: "Compare the file hash with `checksums.txt` on the releases page first. If they match, restore and allow it.",
            },
            squares: {
                title: "Squares or question marks for lines, odd colours",
                cause: "The legacy cmd window cannot render all the box characters and colours SafeComms uses.",
                fix: "Use Windows Terminal. Otherwise switch the code page or run with ASCII output.",
            },
            paste: {
                title: "The 16 words will not paste",
                cause: "Paste shortcuts differ across terminals.",
                fix: "Press Ctrl+V in Windows Terminal, or right click in legacy cmd.",
            },
            preview: {
                title: "A picture shows only as blocks",
                cause: "Terminal previews are drawn with coloured blocks, so detail is limited.",
                fix: "Type `/open` and the image number to view it in your browser. Turn previews off at startup if you prefer.",
            },
            changeLanguage: {
                title: "Change the language in SafeComms",
                cause: "SafeComms follows your system language. Your choice is left unsaved on purpose, because SafeComms keeps no settings file.",
                fix: "Press `L` on the home screen, or start it with the first line here. The other lines last for the life of that terminal window. For English, replace `id` with `en`.",
            },
            nobody: {
                title: "Closed by itself after 30 seconds",
                cause: "The other person did not press Enter within the same 30 seconds, or a differing word placed them in another channel.",
                fix: "Get on a call, count down and press Enter together. Double check all 16 words.",
            },
            words: {
                title: "Wrong words or tampering",
                cause: "The keys on the two sides do not match, usually from a single word mismatch.",
                fix: "Generate 16 new words and start again.",
            },
            oldWords: {
                title: "My words are rejected on the other side",
                cause: "Indonesian words need 0.3.0 or newer on both sides. Earlier versions only know the English list.",
                fix: "Check the version on both sides with this command. If either is below 0.3.0, run `safecomms update` there. On 0.1.0, run the install line once more.",
            },
            mixedWords: {
                title: "Words from two lists are mixed",
                cause: "All 16 words have to come from one list, either English or Indonesian.",
                fix: "Generate 16 new words, then type the exact same set on both sides. Your screens can be in different languages.",
            },
            direct: {
                title: "No direct path",
                cause: "One network blocks direct links, such as strict NAT, a mobile carrier, an office network or a VPN.",
                fix: "Disable the VPN. Try home Wi-Fi or a phone hotspot on one side, then run doctor. SafeComms intentionally has no relay.",
            },
            firewall: {
                title: "Windows Firewall asks for permission",
                cause: "SafeComms sends outbound UDP packets to connect directly. Allowing it lets replies through.",
                fix: "Choose Allow for private and public networks.",
            },
            proxy: {
                title: "Office computer behind a proxy",
                cause: "SafeComms needs the proxy address to reach the rendezvous server.",
                fix: "Set your proxy in the same window, then start SafeComms. The direct link still needs UDP.",
            },
            slow: {
                title: "File transfers are slow",
                cause: "Files travel straight between the two computers, so the slower upload sets the pace.",
                fix: "Starting with 0.2.0, files move over parallel connections. Run this on both sides to make sure both are on 0.2.0 or newer.",
            },
            arriving: {
                title: "A file will not open or save yet",
                cause: "The transfer has not finished yet.",
                fix: "Wait until it reads READY, then run `/open` or `/save` again. If you do not want the file, type `/cancel` and its number.",
            },
            oldVersion: {
                title: "Running 0.1.0 and it will not update",
                cause: "Version 0.1.0 cannot update itself.",
                fix: "Close SafeComms and run the install line once more. From 0.2.0 onwards, it updates itself every time it starts.",
            },
            updateFailed: {
                title: "Update failed",
                cause: "The program folder is not writable, or GitHub could not be reached.",
                fix: "SafeComms keeps running on your current version. Run the install line again to get the new one.",
            },
            updateOff: {
                title: "Turning off automatic updates",
                cause: "Every time SafeComms starts, it checks GitHub for a newer release. If it finds one, it swaps its own file and restarts.",
                fix: "Pass `--no-update` for one run, or set this variable for the life of that terminal window. Run `safecomms update` whenever you want to update manually.",
            },
            oldFile: {
                title: "A `safecomms.exe.old` file appeared next to the program",
                cause: "That is the previous version, kept because it was still running during the update.",
                fix: "Leave it there. SafeComms cleans it up the next time it starts.",
            },
            windowsRemove: {
                title: "Remove SafeComms",
                cause: "One folder and one PATH entry. Nothing else is left behind.",
                fix: "Run the first line to delete the folder, and the second to remove the PATH entry.",
            },
            macPath: {
                title: "`safecomms` is not found",
                cause: "`~/.local/bin` is not on your PATH yet.",
                fix: "Add this line, then open a new terminal.",
            },
            macVerify: {
                title: "The developer cannot be verified",
                cause: "macOS quarantines files downloaded in a browser. Installing with the command avoids this.",
                fix: "Remove the quarantine flag from the downloaded file. Replace `arm64` with `amd64` on an Intel Mac.",
            },
            macRemove: {
                title: "Remove SafeComms",
                cause: "One file only. Nothing else is left behind.",
                fix: "Delete the file.",
            },
            linuxPath: {
                title: "`safecomms` is not found",
                cause: "`~/.local/bin` is not on your PATH yet.",
                fix: "Add this line if you use bash, then open a new terminal.",
            },
            linuxRemove: {
                title: "Remove SafeComms",
                cause: "One file only. Nothing else is left behind.",
                fix: "Delete the file.",
            },
        },
        stillTitle: "Still stuck?",
        still: "Open an issue on GitHub and paste the error message. Never paste your 16 words.",
        report: "Open an issue",
        releases: "Releases page",
    },
    security: {
        title: "Security",
        lead: "What happens from the first word until the session closes, and where the limits sit. The full protocol is on GitHub.",
        contents: "Contents",
        words: {
            title: "From 16 words to keys",
            body: [
                "The 16 words are drawn at random from a list of 2048. That produces 176 bits, far too large to guess one by one. The two lists, English and Indonesian, each hold 2048 words and have the same strength.",
                "Argon2id processes the words locally using 64 MiB of memory. From that output, HKDF derives three separate keys. One names the channel, one seals the introduction and one is mixed into the session keys.",
                "The words are never transmitted and never accepted as command line arguments.",
            ],
        },
        server: {
            title: "What the rendezvous server sees",
            body: [
                "Two computers need each other's address before opening a direct link. That is the entire job of the server at `safecomms.azvya.dev`. It forwards a few sealed frames, then both sides disconnect from it.",
                "The channel name is derived from a key and the current date. Tomorrow it changes, and it cannot be reversed into the 16 words.",
            ],
            sees: "Visible",
            seesItems: [
                "Two IP addresses",
                "The channel name for that day",
                "A few sealed introduction frames",
            ],
            blind: "Hidden",
            blindItems: [
                "Your 16 words",
                "Any key",
                "Messages, photos and files",
                "The contents of the introduction frames",
            ],
            after: "The server stores nothing and logs nothing.",
        },
        flow: {
            title: "The order of a session",
            body: [
                "The server appears only at the start. Once the direct link opens, everything travels straight between the two computers.",
            ],
            alt: "Sequence diagram of a session. Two computers join the rendezvous server under the same channel name within 30 seconds, exchange sealed introductions through it, then disconnect from the server and exchange keys and messages directly until the session is burned.",
            a: "You",
            server: "Server",
            b: "Them",
            steps: {
                channel: "channel name",
                offer: "sealed offer",
                answer: "sealed answer",
                gone: "server let go",
                keys: "X25519 + ML-KEM-768",
                seal: "four seal words",
                chat: "messages and files",
                burn: "/burn",
                window: "30 seconds",
                wiped: "keys wiped",
            },
        },
        handshake: {
            title: "The key exchange",
            body: [
                "The link is a WebRTC data channel directly between the two computers. Inside it, SafeComms negotiates its own keys.",
                "Every session creates fresh X25519 and ML-KEM-768 key pairs and mixes both results with the key from the 16 words. ML-KEM-768 is the FIPS 203 post-quantum standard. Reading a session requires breaking both X25519 and ML-KEM-768.",
                "Those key pairs are wiped when the session ends. Words that leak later cannot open earlier sessions.",
                "The same exchange yields the four seal words. When they match on both screens, you are talking to each other. Reading them aloud is optional.",
            ],
        },
        records: {
            title: "A key for every message",
            body: [
                "Messages and file chunks are encrypted with ChaCha20-Poly1305. Each direction keeps its own key and counter.",
                "After each message, the key advances and the old one is wiped. Any message that is altered, replayed or reordered fails to open and closes the session immediately.",
                "Text lengths are rounded up to a multiple of 256 bytes before encryption.",
            ],
        },
        lanes: {
            title: "Extra lanes for files",
            body: [
                "Starting with 0.2.0, files move over up to four extra direct connections at once. Each lane is opened inside the encrypted session with its own keys. The rendezvous server is not involved, and there is still no relay.",
                "Chat stays on its own connection. If none of the extra lanes open, files simply share that one.",
            ],
        },
        memory: {
            title: "Memory and disk",
            body: [
                "Received files remain in memory. `/open` serves one on `127.0.0.1`, reachable only from your own computer.",
                "Only two things write to disk. `/save` puts a file where you tell it, and an update replaces the program file itself. There is no settings file, log, history or telemetry. The screen and scrollback are cleared on exit.",
                "Text from the other side is stripped of control characters before reaching your terminal.",
            ],
        },
        updates: {
            title: "Automatic updates",
            body: [
                "Every time it starts, SafeComms checks the GitHub releases page for a newer version. If one is out, it downloads the file, checks its SHA-256 against `checksums.txt`, replaces itself and restarts.",
                "That request to GitHub is all it sends. GitHub sees your IP address, just like any other download from there.",
                "Turn it off with `safecomms --no-update` or the environment variable `SAFECOMMS_NO_UPDATE=1`. To update manually, run `safecomms update`.",
                "Updates trust the project's GitHub release, the same way the install line does. Both the program and its checksum come from one place, so anyone who took over that account could ship a harmful version that still passes the check.",
            ],
        },
        limits: { title: "The limits" },
        source: {
            title: "Read it yourself",
            body: [
                "The program, this site and the rendezvous server live in one repository. The protocol document specifies every key, label and size.",
            ],
            protocol: "Protocol version 1",
            code: "Source code",
        },
    },
    lost: {
        title: "This page is not in the file",
        body: "The address may have a typo.",
        home: "Back to the home page",
    },
    foot: {
        line: "Command line chat for two. Free, MIT licence.",
        report: "Report a problem",
        releases: "Releases",
        protocol: "Protocol",
        license: "Licence",
        by: "Made by Azvya",
    },
};

export const COPY = { id, en };
