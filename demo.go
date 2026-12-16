package main

import "fmt"

// DadosDemo são fictícios e fixos (referência: 2026-12-16, verão no sul).
func DadosDemo() Entrada {
	return Entrada{Cidade: "Vale do Sol (fictícia)", Dias: []Dia{
		{Data: "2026-12-10", TempMin: 21, TempMax: 31, ChuvaMM: 0, VentoKmh: 14, Umidade: 58, Condicao: "sol"},
		{Data: "2026-12-11", TempMin: 22, TempMax: 33, ChuvaMM: 0, VentoKmh: 12, Umidade: 52, Condicao: "sol"},
		{Data: "2026-12-12", TempMin: 23, TempMax: 34, ChuvaMM: 4, VentoKmh: 18, Umidade: 64, Condicao: "pancadas à tarde"},
		{Data: "2026-12-13", TempMin: 22, TempMax: 30, ChuvaMM: 18, VentoKmh: 26, Umidade: 78, Condicao: "chuva"},
		{Data: "2026-12-14", TempMin: 19, TempMax: 27, ChuvaMM: 32, VentoKmh: 38, Umidade: 85, Condicao: "frente fria"},
		{Data: "2026-12-15", TempMin: 17, TempMax: 26, ChuvaMM: 2, VentoKmh: 20, Umidade: 66, Condicao: "nublado"},
		{Data: "2026-12-16", TempMin: 18, TempMax: 28, ChuvaMM: 0, VentoKmh: 15, Umidade: 60, Condicao: "sol entre nuvens"},
	}}
}

func TextoResumo(r Resumo) string {
	s := fmt.Sprintf("ARA 188 · Clima & Tempo — %s (%d dias, %s no hemisfério sul)\n", r.Cidade, r.Dias, r.Estacao)
	s += fmt.Sprintf("Temperatura média %.1f °C · mínima do período %.1f °C · máxima %.1f °C · amplitude média %.1f °C\n", r.TempMedia, r.TempMinima, r.TempMaxima, r.AmplitudeMedia)
	s += fmt.Sprintf("Chuva total %.1f mm em %d dia(s) · vento máximo %.0f km/h · umidade média %.0f%%\n", r.ChuvaTotalMM, r.DiasComChuva, r.VentoMaximoKmh, r.UmidadeMedia)
	s += fmt.Sprintf("Tendência %+.1f °C/dia (%s) · estimativa simples p/ próximo dia: média de %.1f °C\n", r.TendenciaGraus, r.Leitura, r.PrevisaoProximo)
	s += "Alertas:\n"
	for _, a := range r.Alertas {
		s += "  - " + a + "\n"
	}
	return s
}

func TextoDemo() string {
	r, _ := Analisa(DadosDemo())
	s := "Demonstração determinística (dados fictícios, referência 2026-12-16)\n"
	s += TextoResumo(r)
	exp, _ := ExplicaFenomeno("frente fria")
	s += fmt.Sprintf("Fenômeno do período — frente fria: %s\n", exp)
	s += fmt.Sprintf("Sensação térmica a 33 °C com 70%% de umidade ≈ %.1f °C (estimativa didática).\n", SensacaoTermica(33, 70))
	return s
}
