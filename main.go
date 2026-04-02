package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

type ReliabilityResults struct {
	HasTask1 bool
	Task1    Task1Data
	HasTask2 bool
	Task2    Task2Data
}

type Task1Data struct {
	Woc, Tvoc, Kaoc, Kpoc float64
	Wdk, Wds              float64
}

type Task2Data struct {
	MWa, MWp, MZ float64
}

const htmlTemplate = `
<!DOCTYPE html>
<html lang="uk">
<head>
    <meta charset="UTF-8">
    <title>Надійність ЕПС | ПР5</title>
    <style>
        :root {
            --primary: #4f46e5;
            --bg: #f8fafc;
            --card-bg: #ffffff;
            --text: #1e293b;
        }
        body { font-family: 'Segoe UI', Tahoma, sans-serif; background-color: var(--bg); color: var(--text); padding: 40px; }
        .container { max-width: 900px; margin: auto; background: white; padding: 30px; border-radius: 12px; box-shadow: 0 4px 10px rgba(0,0,0,0.1); }
        h1, h2 { color: var(--text); }
        h2 { border-bottom: 2px solid var(--bg); padding-bottom: 8px; margin-top: 30px; }
        
        .form-group { margin-bottom: 12px; display: flex; align-items: center; }
        .form-group label { width: 450px; font-weight: 500; font-size: 0.95rem; }
        .form-group input { padding: 6px; border: 1px solid #cbd5e1; border-radius: 4px; width: 80px; margin: 0 5px; }
        
        button { margin-top: 20px; padding: 12px 24px; background: var(--primary); color: white; border: none; border-radius: 6px; cursor: pointer; font-weight: bold; width: 100%; }
        button:hover { background: #4338ca; }
        
        .result-box { margin-top: 25px; padding: 20px; background: #f1f5f9; border-left: 5px solid var(--primary); border-radius: 4px; white-space: pre-wrap; font-family: 'Courier New', monospace; font-weight: bold; }
    </style>
</head>
<body>
    <div class="container">
        <h1>Калькулятор надійності та збитків</h1>

        <h2>Ч. 1. Надійність систем електропередачі</h2>
        <form method="POST" action="/task1">
            <div class="form-group"><label>Вимикач 110 кВ (ω / t_в):</label>
                <input type="number" step="any" name="w_v110" value="0.01"> / <input type="number" step="any" name="tv_v110" value="30">
            </div>
            <div class="form-group"><label>ПЛ-110 кВ (ω на 1 км / довжина / t_в):</label>
                <input type="number" step="any" name="w_pl110" value="0.007"> / <input type="number" step="any" name="len_pl" value="10"> / <input type="number" step="any" name="tv_pl110" value="10">
            </div>
            <div class="form-group"><label>Трансформатор 110/10 (ω / t_в):</label>
                <input type="number" step="any" name="w_t" value="0.015"> / <input type="number" step="any" name="tv_t" value="100">
            </div>
            <div class="form-group"><label>Ввідний вимикач 10 кВ (ω / t_в):</label>
                <input type="number" step="any" name="w_v10" value="0.02"> / <input type="number" step="any" name="tv_v10" value="15">
            </div>
            <div class="form-group"><label>Приєднання 10 кВ (ω / t_в / кількість):</label>
                <input type="number" step="any" name="w_pr" value="0.03"> / <input type="number" step="any" name="tv_pr" value="2"> / <input type="number" step="any" name="n_pr" value="6">
            </div>
            <div class="form-group"><label>Макс. плановий простій t_п.max (год):</label>
                <input type="number" step="any" name="kp_max" value="43">
            </div>
            <div class="form-group"><label>Секційний вимикач 10 кВ (ω):</label>
                <input type="number" step="any" name="w_sv" value="0.02">
            </div>
            <button type="submit">Розрахувати надійність</button>
        </form>
        {{if .HasTask1}}<div class="result-box">
Результати Ч.1:
Частота відмов одноколової системи (ω_ос): {{printf "%.3f" .Task1.Woc}} рік⁻¹
Середня тривалість відновлення (t_в.ос): {{printf "%.2f" .Task1.Tvoc}} год
Коефіцієнт аварійного простою (k_a.ос): {{printf "%.2e" .Task1.Kaoc}}
Коефіцієнт планового простою (k_п.ос): {{printf "%.2e" .Task1.Kpoc}}
Частота відмов двох кіл (ω_дк): {{printf "%.2e" .Task1.Wdk}} рік⁻¹
Частота відмов з секційним вимикачем (ω_дс): {{printf "%.4f" .Task1.Wds}} рік⁻¹</div>{{end}}

        <h2>Ч. 2. Розрахунок збитків</h2>
        <form method="POST" action="/task2">
            <div class="form-group"><label>Питомі збитки аварійні З_пер.а (грн/кВт·год):</label> <input type="number" step="any" name="z_a" value="23.6"></div>
            <div class="form-group"><label>Питомі збитки планові З_пер.п (грн/кВт·год):</label> <input type="number" step="any" name="z_p" value="17.6"></div>
            <div class="form-group"><label>Частота відмов ТП, ω (рік⁻¹):</label> <input type="number" step="any" name="w_tp" value="0.01"></div>
            <div class="form-group"><label>Середній час відновлення t_в (років):</label> <input type="number" step="any" name="tv_tp" value="0.045"></div>
            <div class="form-group"><label>Коеф. планового простою k_п:</label> <input type="number" step="any" name="kp_tp" value="0.004"></div>
            <div class="form-group"><label>Потужність P_м (кВт):</label> <input type="number" step="any" name="pm" value="5120"></div>
            <div class="form-group"><label>Час використання T_м (год):</label> <input type="number" step="any" name="tm" value="6451"></div>
            <button type="submit">Розрахувати збитки</button>
        </form>
        {{if .HasTask2}}<div class="result-box">
Результати Ч.2:
Мат. сподівання аварійного недовідпуску: {{printf "%.2f" .Task2.MWa}} кВт·год
Мат. сподівання планового недовідпуску: {{printf "%.2f" .Task2.MWp}} кВт·год
Математичне сподівання загальних збитків: {{printf "%.2f" .Task2.MZ}} грн</div>{{end}}
    </div>
</body>
</html>
`

func getF(r *http.Request, key string) float64 {
	val, _ := strconv.ParseFloat(r.FormValue(key), 64)
	return val
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("main").Parse(htmlTemplate))
	tmpl.Execute(w, ReliabilityResults{})
}

func task1(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	w_v110, tv_v110 := getF(r, "w_v110"), getF(r, "tv_v110")
	w_pl110, len_pl, tv_pl110 := getF(r, "w_pl110"), getF(r, "len_pl"), getF(r, "tv_pl110")
	w_t, tv_t := getF(r, "w_t"), getF(r, "tv_t")
	w_v10, tv_v10 := getF(r, "w_v10"), getF(r, "tv_v10")
	w_pr, tv_pr, n_pr := getF(r, "w_pr"), getF(r, "tv_pr"), getF(r, "n_pr")
	kp_max, w_sv := getF(r, "kp_max"), getF(r, "w_sv")

	w_oc := w_v110 + (w_pl110 * len_pl) + w_t + w_v10 + (w_pr * n_pr)
	tv_oc := (w_v110*tv_v110 + (w_pl110*len_pl)*tv_pl110 + w_t*tv_t + w_v10*tv_v10 + (w_pr*n_pr)*tv_pr) / w_oc
	ka_oc := (w_oc * tv_oc) / 8760
	kp_oc := 1.2 * kp_max / 8760

	w_dk := 2 * w_oc * (ka_oc + kp_oc)
	w_ds := w_dk + w_sv

	data := Task1Data{Woc: w_oc, Tvoc: tv_oc, Kaoc: ka_oc, Kpoc: kp_oc, Wdk: w_dk, Wds: w_ds}
	template.Must(template.New("main").Parse(htmlTemplate)).Execute(w, ReliabilityResults{HasTask1: true, Task1: data})
}

func task2(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	za, zp, w_tp, tv_tp, kp_tp, pm, tm := getF(r, "z_a"), getF(r, "z_p"), getF(r, "w_tp"), getF(r, "tv_tp"), getF(r, "kp_tp"), getF(r, "pm"), getF(r, "tm")

	mWa := w_tp * tv_tp * pm * tm
	mWp := kp_tp * pm * tm
	data := Task2Data{MWa: mWa, MWp: mWp, MZ: za*mWa + zp*mWp}
	template.Must(template.New("main").Parse(htmlTemplate)).Execute(w, ReliabilityResults{HasTask2: true, Task2: data})
}

func main() {
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/task1", task1)
	http.HandleFunc("/task2", task2)
	fmt.Println("Reliability Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
