package main

import (
	"strings"
	"testing"
)

func TestEstacaoSul(t *testing.T) {
	casos := map[int]string{1: "verão", 4: "outono", 7: "inverno", 10: "primavera", 12: "verão"}
	for mes, quer := range casos {
		if got := Estacao(mes); got != quer {
			t.Errorf("Estacao(%d)=%q, quer %q", mes, got, quer)
		}
	}
}
func TestSensacao(t *testing.T) {
	if SensacaoTermica(25, 90) != 25 {
		t.Error("abaixo de 27 °C a sensação é a própria temperatura")
	}
	if SensacaoTermica(33, 70) <= 33 {
		t.Error("calor úmido deve elevar a sensação")
	}
}
func TestClassificaChuva(t *testing.T) {
	if ClassificaChuva(0) != "sem chuva" || !strings.Contains(ClassificaChuva(40), "muito forte") {
		t.Error("classificação de chuva errada")
	}
}
func TestFenomeno(t *testing.T) {
	if _, ok := ExplicaFenomeno("Frente Fria"); !ok {
		t.Error("deveria achar frente fria sem diferenciar caixa")
	}
	if _, ok := ExplicaFenomeno("chuva de meteoros"); ok {
		t.Error("não deveria inventar fenômeno")
	}
}
func TestAnalisaDemo(t *testing.T) {
	r, err := Analisa(DadosDemo())
	if err != nil {
		t.Fatal(err)
	}
	if r.Dias != 7 || r.Estacao != "verão" || r.TempMaxima != 34 || r.TempMinima != 17 {
		t.Errorf("resumo inesperado: %+v", r)
	}
	if r.ChuvaTotalMM != 56 || r.DiasComChuva != 4 {
		t.Errorf("chuva: total %.1f dias %d", r.ChuvaTotalMM, r.DiasComChuva)
	}
	if r.TendenciaGraus >= 0 {
		t.Errorf("semana com frente fria deveria resfriar, tendência %.1f", r.TendenciaGraus)
	}
	achou := false
	for _, a := range r.Alertas {
		if strings.Contains(a, "chuva muito forte") {
			achou = true
		}
	}
	if !achou {
		t.Error("dia de 32 mm deveria gerar alerta")
	}
}
func TestAnalisaErros(t *testing.T) {
	if _, err := Analisa(Entrada{}); err == nil {
		t.Error("sem cidade/dias deveria falhar")
	}
	e := DadosDemo()
	e.Dias[0].TempMax = 1
	if _, err := Analisa(e); err == nil {
		t.Error("temp_max < temp_min deveria falhar")
	}
	e = DadosDemo()
	e.Dias[0].Umidade = 140
	if _, err := Analisa(e); err == nil {
		t.Error("umidade > 100 deveria falhar")
	}
}
func TestDemoEGraficoDeterministicos(t *testing.T) {
	if TextoDemo() != TextoDemo() || GraficoSVG() != GraficoSVG() {
		t.Error("demo/gráfico devem ser determinísticos")
	}
	if !strings.Contains(GraficoSVG(), "<svg") || !strings.Contains(TextoDemo(), "Vale do Sol") {
		t.Error("conteúdo esperado ausente")
	}
}
