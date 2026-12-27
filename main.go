package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Destinasi struct {
	PlaceID     string
	PlaceName   string
	Category    string
	City        string
	Price       int
	Rating      string
	TimeMinutes int
}

type JadwalSampel struct {
	Nomor       int
	UrutanRute  string
	TotalHarga  int
	TotalDurasi int
}

var datasetGlobal = []Destinasi{
	{"1", "Monumen Nasional", "Budaya", "Jakarta", 20000, "4.6", 90},
	{"2", "Kota Tua", "Budaya", "Jakarta", 0, "4.5", 120},
	{"3", "Taman Impian Jaya Ancol", "Taman Hiburan", "Jakarta", 25000, "4.5", 180},
	{"4", "TMII", "Budaya", "Jakarta", 25000, "4.5", 180},
	{"5", "Ragunan", "Cagar Alam", "Jakarta", 4000, "4.5", 150},
}

func ambilDestinasiUji(kota string, jumlahN int) []Destinasi {
	var kandidat, hasil []Destinasi
	var i, k int

	for i = 0; i < len(datasetGlobal); i++ {
		if kota == "Semua" || datasetGlobal[i].City == kota {
			kandidat = append(kandidat, datasetGlobal[i])
		}
	}
	if len(kandidat) == 0 {
		kandidat = datasetGlobal
	}

	for k = 0; k < jumlahN && len(kandidat) > 0; k++ {
		hasil = append(hasil, kandidat[k%len(kandidat)])
	}
	return hasil
}

func permutasiIteratif(data []Destinasi, batasSampel int) (int64, int64, [][]Destinasi) {
	var n, i int
	var hitung, jumlahSwap int64
	var arr, salinan []Destinasi
	var c []int
	var sampel [][]Destinasi
	var simpan func()

	n = len(data)
	if n == 0 {
		return 0, 0, nil
	}

	arr = make([]Destinasi, n)
	copy(arr, data)
	c = make([]int, n)

	simpan = func() {
		hitung++
		if len(sampel) < batasSampel {
			salinan = make([]Destinasi, n)
			copy(salinan, arr)
			sampel = append(sampel, salinan)
		}
	}

	simpan()
	i = 0
	for i < n {
		if c[i] < i {
			if i%2 == 0 {
				arr[0], arr[i] = arr[i], arr[0]
			} else {
				arr[c[i]], arr[i] = arr[i], arr[c[i]]
			}
			jumlahSwap++
			simpan()
			c[i]++
			i = 0
		} else {
			c[i] = 0
			i++
		}
	}
	return hitung, jumlahSwap, sampel
}

func permutasiRekursif(data []Destinasi, batasSampel int) (int64, int64, [][]Destinasi) {
	var n int
	var hitung, jumlahSwap int64
	var arr []Destinasi
	var sampel [][]Destinasi
	var heap func(ukuran int)

	n = len(data)
	if n == 0 {
		return 0, 0, nil
	}

	arr = make([]Destinasi, n)
	copy(arr, data)

	heap = func(ukuran int) {
		var i int
		var salinan []Destinasi

		if ukuran == 1 {
			hitung++
			if len(sampel) < batasSampel {
				salinan = make([]Destinasi, n)
				copy(salinan, arr)
				sampel = append(sampel, salinan)
			}
			return
		}

		heap(ukuran - 1)
		for i = 0; i < ukuran-1; i++ {
			if ukuran%2 == 0 {
				arr[i], arr[ukuran-1] = arr[ukuran-1], arr[i]
			} else {
				arr[0], arr[ukuran-1] = arr[ukuran-1], arr[0]
			}
			jumlahSwap++
			heap(ukuran - 1)
		}
	}

	heap(n)
	return hitung, jumlahSwap, sampel
}

func formatSampelJadwal(raw [][]Destinasi) []JadwalSampel {
	var hasil []JadwalSampel
	var i, j, totalHarga, totalDurasi int
	var rute string
	var item JadwalSampel

	hasil = make([]JadwalSampel, 0, len(raw))
	for i = 0; i < len(raw); i++ {
		rute = ""
		totalHarga = 0
		totalDurasi = 0
		for j = 0; j < len(raw[i]); j++ {
			if j > 0 {
				rute += " -> "
			}
			rute += raw[i][j].PlaceName
			totalHarga += raw[i][j].Price
			totalDurasi += raw[i][j].TimeMinutes
		}
		item = JadwalSampel{
			Nomor:       i + 1,
			UrutanRute:  rute,
			TotalHarga:  totalHarga,
			TotalDurasi: totalDurasi,
		}
		hasil = append(hasil, item)
	}
	return hasil
}

func main() {
	var n, batasSampel, i int
	var data []Destinasi
	var totIter, swapIter, totRek, swapRek int64
	var rawIter [][]Destinasi
	var daftarSampel []JadwalSampel

	n = 4
	batasSampel = 5
	data = ambilDestinasiUji("Jakarta", n)

	totIter, swapIter, rawIter = permutasiIteratif(data, batasSampel)
	totRek, swapRek, _ = permutasiRekursif(data, batasSampel)

	fmt.Printf("Jumlah destinasi (n): %d\n", n)
	fmt.Printf("Iteratif -> %d permutasi, %d swap\n", totIter, swapIter)
	fmt.Printf("Rekursif -> %d permutasi, %d swap\n\n", totRek, swapRek)

	fmt.Println("Contoh urutan jadwal:")
	daftarSampel = formatSampelJadwal(rawIter)
	for i = 0; i < len(daftarSampel); i++ {
		fmt.Printf("%d. %s | Rp%d | %d menit\n",
			daftarSampel[i].Nomor,
			daftarSampel[i].UrutanRute,
			daftarSampel[i].TotalHarga,
			daftarSampel[i].TotalDurasi,
		)
	}
	jalankanServerWeb()
}

type BenchmarkRow struct {
	N         int     `json:"n"`
	Permutasi int64   `json:"permutasi"`
	Swap      int64   `json:"swap"`
	CallsRek  int64   `json:"calls_rek"`
	IterUs    float64 `json:"iter_us"`
	RekUs     float64 `json:"rek_us"`
	DiffUs    float64 `json:"diff_us"`
	Ratio     float64 `json:"ratio"`
	IterText  string  `json:"iter_text"`
	RekText   string  `json:"rek_text"`
	DiffText  string  `json:"diff_text"`
	RatioText string  `json:"ratio_text"`
	PermText  string  `json:"perm_text"`
	SwapText  string  `json:"swap_text"`
	CallsText string  `json:"calls_text"`
}

type CityStat struct {
	City      string
	Count     int
	AvgPrice  string
	AvgDurasi string
	AvgRating string
}

type PageData struct {
	SumberDataset string
	TotalDest     int
	TotalRatings  int
	TotalPackages int
	TotalUsers    int
	Cities        []string
	SelectedCity  string
	SelectedMode  string
	ModeLabel     string
	PrimaryN      int
	BatasSampel   int
	SizesRaw      string
	ShowIter      bool
	ShowRek       bool
	DestinasiUji  []Destinasi
	SampelJadwal  []JadwalSampel
	PrimaryPerm   string
	PrimarySwap   string
	PrimaryCalls  string
	PrimaryIterUs string
	PrimaryRekUs  string
	PrimaryDiffUs string
	PrimaryRatio  string
	Rows          []BenchmarkRow
	RowsJSON      string
	CityStats     []CityStat
	ErrorMessage  string
}

var sinkHitung int64
var sinkSwap int64

func muatDestinasiCSV(namaFile string) ([]Destinasi, bool) {
	var file *os.File
	var err error
	var reader *csv.Reader
	var rows [][]string
	var hasil []Destinasi
	var i int
	var row []string
	var harga int
	var durasi int
	var parsedFloat float64
	var errHarga error
	var errDurasi error
	var item Destinasi

	file, err = os.Open(namaFile)
	if err != nil {
		return nil, false
	}
	defer file.Close()

	reader = csv.NewReader(file)
	rows, err = reader.ReadAll()
	if err != nil || len(rows) <= 1 {
		return nil, false
	}

	hasil = make([]Destinasi, 0, len(rows)-1)
	i = 1
	for i < len(rows) {
		row = rows[i]
		if len(row) >= 8 {
			harga = 0
			harga, errHarga = strconv.Atoi(strings.TrimSpace(row[5]))
			if errHarga != nil {
				harga = 0
			}
			durasi = 60
			if strings.TrimSpace(row[7]) != "" {
				parsedFloat, errDurasi = strconv.ParseFloat(strings.TrimSpace(row[7]), 64)
				if errDurasi == nil && parsedFloat > 0 {
					durasi = int(parsedFloat)
				}
			}
			item = Destinasi{
				PlaceID:     strings.TrimSpace(row[0]),
				PlaceName:   strings.TrimSpace(row[1]),
				Category:    strings.TrimSpace(row[3]),
				City:        strings.TrimSpace(row[4]),
				Price:       harga,
				Rating:      strings.TrimSpace(row[6]),
				TimeMinutes: durasi,
			}
			if item.PlaceName != "" {
				hasil = append(hasil, item)
			}
		}
		i = i + 1
	}

	if len(hasil) == 0 {
		return nil, false
	}
	return hasil, true
}

func hitungBarisCSV(namaFile string) int {
	var file *os.File
	var err error
	var reader *csv.Reader
	var rows [][]string

	file, err = os.Open(namaFile)
	if err != nil {
		return 0
	}
	defer file.Close()

	reader = csv.NewReader(file)
	rows, err = reader.ReadAll()
	if err != nil || len(rows) <= 1 {
		return 0
	}
	return len(rows) - 1
}

func daftarKotaUnik(data []Destinasi) []string {
	var seen map[string]bool
	var hasil []string
	var i int
	var kota string

	seen = make(map[string]bool)
	hasil = []string{"Semua"}
	i = 0
	for i < len(data) {
		kota = data[i].City
		if kota != "" && seen[kota] == false {
			seen[kota] = true
			hasil = append(hasil, kota)
		}
		i = i + 1
	}
	return hasil
}

func hitungStatKota(data []Destinasi, cities []string) []CityStat {
	var hasil []CityStat
	var i int
	var j int
	var kota string
	var jumlah int
	var sumHarga int
	var sumDurasi int
	var sumRating float64
	var cntRating int
	var r float64
	var errR error
	var avgHarga float64
	var avgDurasi float64
	var avgRating float64

	hasil = make([]CityStat, 0)
	i = 0
	for i < len(cities) {
		kota = cities[i]
		if kota != "Semua" {
			jumlah = 0
			sumHarga = 0
			sumDurasi = 0
			sumRating = 0.0
			cntRating = 0
			j = 0
			for j < len(data) {
				if data[j].City == kota {
					jumlah = jumlah + 1
					sumHarga = sumHarga + data[j].Price
					sumDurasi = sumDurasi + data[j].TimeMinutes
					r, errR = strconv.ParseFloat(data[j].Rating, 64)
					if errR == nil {
						sumRating = sumRating + r
						cntRating = cntRating + 1
					}
				}
				j = j + 1
			}
			avgHarga = 0.0
			avgDurasi = 0.0
			avgRating = 0.0
			if jumlah > 0 {
				avgHarga = float64(sumHarga) / float64(jumlah)
				avgDurasi = float64(sumDurasi) / float64(jumlah)
			}
			if cntRating > 0 {
				avgRating = sumRating / float64(cntRating)
			}
			hasil = append(hasil, CityStat{
				City:      kota,
				Count:     jumlah,
				AvgPrice:  fmt.Sprintf("Rp %.0f", avgHarga),
				AvgDurasi: fmt.Sprintf("%.0f menit", avgDurasi),
				AvgRating: fmt.Sprintf("%.2f", avgRating),
			})
		}
		i = i + 1
	}
	return hasil
}

func hitungPanggilanHeap(n int) int64 {
	var total int64
	var k int

	total = 1
	k = 2
	for k <= n {
		total = int64(k)*total + 1
		k = k + 1
	}
	return total
}

func tentukanPengulangan(n int) int {
	if n <= 4 {
		return 2000
	}
	if n == 5 {
		return 800
	}
	if n == 6 {
		return 150
	}
	if n == 7 {
		return 25
	}
	if n == 8 {
		return 4
	}
	return 1
}

func ukurIteratifUs(data []Destinasi, batasSampel int, repeats int) (float64, int64, int64, [][]Destinasi) {
	var start time.Time
	var elapsed time.Duration
	var r int
	var hitung int64
	var swap int64
	var sampel [][]Destinasi
	var avgUs float64

	start = time.Now()
	r = 0
	for r < repeats {
		hitung, swap, sampel = permutasiIteratif(data, batasSampel)
		sinkHitung = hitung
		sinkSwap = swap
		r = r + 1
	}
	elapsed = time.Since(start)
	avgUs = (float64(elapsed.Nanoseconds()) / float64(repeats)) / 1000.0
	return avgUs, hitung, swap, sampel
}

func ukurRekursifUs(data []Destinasi, batasSampel int, repeats int) (float64, int64, int64, [][]Destinasi) {
	var start time.Time
	var elapsed time.Duration
	var r int
	var hitung int64
	var swap int64
	var sampel [][]Destinasi
	var avgUs float64

	start = time.Now()
	r = 0
	for r < repeats {
		hitung, swap, sampel = permutasiRekursif(data, batasSampel)
		sinkHitung = hitung
		sinkSwap = swap
		r = r + 1
	}
	elapsed = time.Since(start)
	avgUs = (float64(elapsed.Nanoseconds()) / float64(repeats)) / 1000.0
	return avgUs, hitung, swap, sampel
}

func formatRibuan(angka int64) string {
	var s string
	var n int
	var sb strings.Builder
	var i int
	var sisa int

	s = strconv.FormatInt(angka, 10)
	n = len(s)
	i = 0
	for i < n {
		if i > 0 {
			sisa = n - i
			if sisa%3 == 0 {
				sb.WriteString(".")
			}
		}
		sb.WriteByte(s[i])
		i = i + 1
	}
	return sb.String()
}

func parseSizes(raw string, maxN int) []int {
	var parts []string
	var seen map[int]bool
	var hasil []int
	var i int
	var clean string
	var val int
	var err error
	var k int

	seen = make(map[int]bool)
	hasil = make([]int, 0)
	parts = strings.Split(raw, ",")
	i = 0
	for i < len(parts) {
		clean = strings.TrimSpace(parts[i])
		if clean != "" {
			val, err = strconv.Atoi(clean)
			if err == nil && val >= 1 && val <= 10 && seen[val] == false {
				seen[val] = true
				hasil = append(hasil, val)
			}
		}
		i = i + 1
	}

	if len(hasil) == 0 {
		k = 1
		for k <= maxN {
			hasil = append(hasil, k)
			k = k + 1
		}
	}

	sort.Ints(hasil)
	return hasil
}

func deretDefault(maxN int) string {
	var sb strings.Builder
	var k int

	k = 1
	for k <= maxN {
		if k > 1 {
			sb.WriteString(", ")
		}
		sb.WriteString(strconv.Itoa(k))
		k = k + 1
	}
	return sb.String()
}

func jalankanServerWeb() {
	var loaded []Destinasi
	var ok bool
	var sumber string
	var totalRatings int
	var totalPackages int
	var totalUsers int
	var cities []string
	var cityStats []CityStat
	var tmpl *template.Template
	var errTmpl error
	var fs http.Handler

	sumber = "datasetGlobal bawaan (5 destinasi Jakarta)"
	loaded, ok = muatDestinasiCSV("tourism_with_id.csv")
	if ok == true {
		datasetGlobal = loaded
		sumber = "tourism_with_id.csv"
	}

	totalRatings = hitungBarisCSV("tourism_rating.csv")
	totalPackages = hitungBarisCSV("package_tourism.csv")
	totalUsers = hitungBarisCSV("user.csv")
	cities = daftarKotaUnik(datasetGlobal)
	cityStats = hitungStatKota(datasetGlobal, cities)

	tmpl, errTmpl = template.ParseFiles("templates/index.html")
	if errTmpl != nil {
		fmt.Println("Gagal membaca templates/index.html:", errTmpl)
		return
	}

	fs = http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var mode string
		var selectedCity string
		var primaryN int
		var batasSampel int
		var sizesRaw string
		var errMsg string
		var nParam string
		var sParam string
		var parsed int
		var parseErr error
		var sizes []int
		var rows []BenchmarkRow
		var i int
		var sz int
		var dataUji []Destinasi
		var repeats int
		var iUs float64
		var rUs float64
		var totI int64
		var swpI int64
		var totR int64
		var swpR int64
		var rawI [][]Destinasi
		var rawR [][]Destinasi
		var calls int64
		var diff float64
		var ratio float64
		var primaryFound bool
		var primaryData []Destinasi
		var primaryRep int
		var pIterUs float64
		var pRekUs float64
		var pTotI int64
		var pSwpI int64
		var pTotR int64
		var pSwpR int64
		var pRawI [][]Destinasi
		var pRawR [][]Destinasi
		var sampelFinal [][]Destinasi
		var showIter bool
		var showRek bool
		var modeLabel string
		var jsonBytes []byte
		var page PageData

		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		mode = r.URL.Query().Get("mode")
		if mode != "iterative" && mode != "recursive" && mode != "both" {
			mode = "both"
		}

		selectedCity = r.URL.Query().Get("city")
		if selectedCity == "" {
			selectedCity = "Jakarta"
		}

		primaryN = 8
		errMsg = ""
		nParam = strings.TrimSpace(r.URL.Query().Get("n"))
		if nParam != "" {
			parsed, parseErr = strconv.Atoi(nParam)
			if parseErr != nil || parsed < 1 || parsed > 10 {
				errMsg = "Ukuran masukan n dibatasi pada rentang 1 hingga 10 karena kompleksitas faktorial O(n!) tumbuh sangat cepat."
			} else {
				primaryN = parsed
			}
		}

		batasSampel = 5
		sParam = strings.TrimSpace(r.URL.Query().Get("sampel"))
		if sParam != "" {
			parsed, parseErr = strconv.Atoi(sParam)
			if parseErr == nil && parsed >= 1 && parsed <= 50 {
				batasSampel = parsed
			}
		}

		sizesRaw = strings.TrimSpace(r.URL.Query().Get("sizes"))
		if sizesRaw == "" {
			sizesRaw = deretDefault(primaryN)
		}

		sizes = parseSizes(sizesRaw, primaryN)
		rows = make([]BenchmarkRow, 0, len(sizes))
		primaryFound = false

		i = 0
		for i < len(sizes) {
			sz = sizes[i]
			dataUji = ambilDestinasiUji(selectedCity, sz)
			repeats = tentukanPengulangan(sz)
			iUs, totI, swpI, rawI = ukurIteratifUs(dataUji, batasSampel, repeats)
			rUs, totR, swpR, rawR = ukurRekursifUs(dataUji, batasSampel, repeats)
			if totR != totI {
				totI = totR
			}
			if swpR != swpI {
				swpI = swpR
			}
			calls = hitungPanggilanHeap(sz)
			diff = math.Abs(rUs - iUs)
			ratio = 0.0
			if iUs > 0.0 {
				ratio = rUs / iUs
			}

			if sz == primaryN {
				primaryFound = true
				primaryData = dataUji
				pIterUs = iUs
				pRekUs = rUs
				pTotI = totI
				pSwpI = swpI
				pRawI = rawI
				pRawR = rawR
			}

			rows = append(rows, BenchmarkRow{
				N:         sz,
				Permutasi: totI,
				Swap:      swpI,
				CallsRek:  calls,
				IterUs:    iUs,
				RekUs:     rUs,
				DiffUs:    diff,
				Ratio:     ratio,
				IterText:  fmt.Sprintf("%.2f us", iUs),
				RekText:   fmt.Sprintf("%.2f us", rUs),
				DiffText:  fmt.Sprintf("%.2f us", diff),
				RatioText: fmt.Sprintf("%.2fx", ratio),
				PermText:  formatRibuan(totI),
				SwapText:  formatRibuan(swpI),
				CallsText: formatRibuan(calls),
			})
			i = i + 1
		}

		if primaryFound == false {
			primaryData = ambilDestinasiUji(selectedCity, primaryN)
			primaryRep = tentukanPengulangan(primaryN)
			pIterUs, pTotI, pSwpI, pRawI = ukurIteratifUs(primaryData, batasSampel, primaryRep)
			pRekUs, pTotR, pSwpR, pRawR = ukurRekursifUs(primaryData, batasSampel, primaryRep)
			if pTotR != pTotI {
				pTotI = pTotR
			}
			if pSwpR != pSwpI {
				pSwpI = pSwpR
			}
		}

		showIter = true
		showRek = true
		modeLabel = "Keduanya (Iteratif dan Rekursif)"
		sampelFinal = pRawI
		if mode == "iterative" {
			showRek = false
			modeLabel = "Iteratif Saja"
			sampelFinal = pRawI
		}
		if mode == "recursive" {
			showIter = false
			modeLabel = "Rekursif Saja"
			sampelFinal = pRawR
		}

		diff = math.Abs(pRekUs - pIterUs)
		ratio = 0.0
		if pIterUs > 0.0 {
			ratio = pRekUs / pIterUs
		}

		jsonBytes, _ = json.Marshal(rows)

		page = PageData{
			SumberDataset: sumber,
			TotalDest:     len(datasetGlobal),
			TotalRatings:  totalRatings,
			TotalPackages: totalPackages,
			TotalUsers:    totalUsers,
			Cities:        cities,
			SelectedCity:  selectedCity,
			SelectedMode:  mode,
			ModeLabel:     modeLabel,
			PrimaryN:      primaryN,
			BatasSampel:   batasSampel,
			SizesRaw:      sizesRaw,
			ShowIter:      showIter,
			ShowRek:       showRek,
			DestinasiUji:  primaryData,
			SampelJadwal:  formatSampelJadwal(sampelFinal),
			PrimaryPerm:   formatRibuan(pTotI),
			PrimarySwap:   formatRibuan(pSwpI),
			PrimaryCalls:  formatRibuan(hitungPanggilanHeap(primaryN)),
			PrimaryIterUs: fmt.Sprintf("%.2f us", pIterUs),
			PrimaryRekUs:  fmt.Sprintf("%.2f us", pRekUs),
			PrimaryDiffUs: fmt.Sprintf("%.2f us", diff),
			PrimaryRatio:  fmt.Sprintf("%.2fx", ratio),
			Rows:          rows,
			RowsJSON:      string(jsonBytes),
			CityStats:     cityStats,
			ErrorMessage:  errMsg,
		}

		tmpl.Execute(w, page)
	})

	fmt.Println("Server berjalan pada http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
