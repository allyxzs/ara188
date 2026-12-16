package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const Versao = "1.0.0"
const Porta = 1880

// Dia é uma observação/previsão diária informada pelo usuário.
type Dia struct {
	Data     string  `json:"data"`
	TempMin  float64 `json:"temp_min"`
	TempMax  float64 `json:"temp_max"`
	ChuvaMM  float64 `json:"chuva_mm"`
	VentoKmh float64 `json:"vento_kmh"`
	Umidade  float64 `json:"umidade"`
	Condicao string  `json:"condicao"`
}

// Entrada é o arquivo JSON de entrada do comando analisar.
type Entrada struct {
	Cidade string `json:"cidade"`
	Dias   []Dia  `json:"dias"`
}

// Resumo é o resultado da análise de um período.
type Resumo struct {
	Cidade          string   `json:"cidade"`
	Dias            int      `json:"dias"`
	Estacao         string   `json:"estacao"`
	TempMedia       float64  `json:"temp_media"`
	TempMinima      float64  `json:"temp_minima"`
	TempMaxima      float64  `json:"temp_maxima"`
	AmplitudeMedia  float64  `json:"amplitude_media"`
	ChuvaTotalMM    float64  `json:"chuva_total_mm"`
	DiasComChuva    int      `json:"dias_com_chuva"`
	VentoMaximoKmh  float64  `json:"vento_maximo_kmh"`
	UmidadeMedia    float64  `json:"umidade_media"`
	TendenciaGraus  float64  `json:"tendencia_graus_por_dia"`
	PrevisaoProximo float64  `json:"previsao_proximo_dia_media"`
	Alertas         []string `json:"alertas"`
	Leitura         string   `json:"leitura"`
}

func arredonda(v float64) float64 { return math.Round(v*10) / 10 }

// Estacao devolve a estação do ano no hemisfério sul para um mês (1–12).
func Estacao(mes int) string {
	switch {
	case mes == 12 || mes <= 2:
		return "verão"
	case mes <= 5:
		return "outono"
	case mes <= 8:
		return "inverno"
	default:
		return "primavera"
	}
}

// SensacaoTermica aproxima a sensação pelo índice de calor simplificado
// (válido como estimativa didática, não como boletim oficial).
func SensacaoTermica(temp, umidade float64) float64 {
	if temp < 27 || umidade < 40 {
		return arredonda(temp)
	}
	extra := (umidade - 40) / 10 * (temp - 26) * 0.35
	return arredonda(temp + extra)
}

// ClassificaChuva traduz mm/dia para linguagem do dia a dia.
func ClassificaChuva(mm float64) string {
	switch {
	case mm <= 0:
		return "sem chuva"
	case mm < 2.5:
		return "chuva fraca (garoa a leve)"
	case mm < 10:
		return "chuva moderada"
	case mm < 25:
		return "chuva forte"
	default:
		return "chuva muito forte — atenção a alagamentos"
	}
}

// Fenomenos é o glossário explicativo embutido.
var Fenomenos = map[string]string{
	"frente fria":      "Massa de ar frio que avança e empurra o ar quente: costuma trazer chuva na passagem e queda de temperatura depois.",
	"frente quente":    "Massa de ar quente que avança sobre o ar frio: chuva leve e prolongada, depois esquenta.",
	"el niño":          "Aquecimento anormal das águas do Pacífico equatorial; no Brasil tende a aumentar a chuva no Sul e a seca no Norte/Nordeste.",
	"la niña":          "Resfriamento anormal do Pacífico equatorial; efeitos em geral opostos aos do El Niño.",
	"inversão térmica": "Camada de ar quente sobre ar frio junto ao solo: prende poluentes e favorece nevoeiro nas manhãs de inverno.",
	"ilha de calor":    "Cidade mais quente que o entorno por asfalto, concreto e pouca vegetação — pode passar de 5 °C de diferença.",
	"ciclone":          "Sistema de baixa pressão com ventos girando ao redor do centro; no hemisfério sul gira no sentido horário.",
	"anticiclone":      "Sistema de alta pressão, céu limpo e tempo estável; no hemisfério sul gira no sentido anti-horário.",
	"granizo":          "Pedras de gelo formadas em nuvens de tempestade altas (cumulonimbus), com correntes ascendentes fortes.",
	"geada":            "Gelo que se forma sobre superfícies quando a temperatura junto ao solo cai a 0 °C ou menos em noite limpa e calma.",
	"umidade relativa": "Quanto vapor de água o ar carrega em relação ao máximo que ele suportaria naquela temperatura (em %).",
	"ponto de orvalho": "Temperatura em que o vapor do ar condensa: abaixo dela forma orvalho, nevoeiro ou nuvem.",
}

// ExplicaFenomeno busca no glossário (sem diferenciar maiúsculas).
func ExplicaFenomeno(nome string) (string, bool) {
	v, ok := Fenomenos[strings.ToLower(strings.TrimSpace(nome))]
	return v, ok
}

// NomesFenomenos lista o glossário em ordem alfabética.
func NomesFenomenos() []string {
	nomes := make([]string, 0, len(Fenomenos))
	for k := range Fenomenos {
		nomes = append(nomes, k)
	}
	sort.Strings(nomes)
	return nomes
}

func valida(e Entrada) error {
	if strings.TrimSpace(e.Cidade) == "" {
		return fmt.Errorf("campo cidade é obrigatório")
	}
	if len(e.Dias) == 0 {
		return fmt.Errorf("informe pelo menos um dia em dias[]")
	}
	for i, d := range e.Dias {
		if _, err := time.Parse("2006-01-02", d.Data); err != nil {
			return fmt.Errorf("dias[%d].data deve ser AAAA-MM-DD", i)
		}
		if d.TempMax < d.TempMin {
			return fmt.Errorf("dias[%d]: temp_max menor que temp_min", i)
		}
		if d.ChuvaMM < 0 || d.VentoKmh < 0 {
			return fmt.Errorf("dias[%d]: chuva_mm e vento_kmh não podem ser negativos", i)
		}
		if d.Umidade < 0 || d.Umidade > 100 {
			return fmt.Errorf("dias[%d]: umidade deve estar entre 0 e 100", i)
		}
	}
	return nil
}

// Analisa resume o período: médias, extremos, tendência (regressão linear
// da temperatura média) e uma estimativa simples do próximo dia.
func Analisa(e Entrada) (Resumo, error) {
	if err := valida(e); err != nil {
		return Resumo{}, err
	}
	dias := append([]Dia(nil), e.Dias...)
	sort.Slice(dias, func(i, j int) bool { return dias[i].Data < dias[j].Data })
	r := Resumo{Cidade: e.Cidade, Dias: len(dias), TempMinima: dias[0].TempMin, TempMaxima: dias[0].TempMax, Alertas: []string{}}
	primeira, _ := time.Parse("2006-01-02", dias[0].Data)
	r.Estacao = Estacao(int(primeira.Month()))
	var somaMedia, somaAmp, somaUmidade, sx, sy, sxx, sxy float64
	for i, d := range dias {
		media := (d.TempMin + d.TempMax) / 2
		somaMedia += media
		somaAmp += d.TempMax - d.TempMin
		somaUmidade += d.Umidade
		r.ChuvaTotalMM += d.ChuvaMM
		if d.ChuvaMM > 0 {
			r.DiasComChuva++
		}
		if d.TempMin < r.TempMinima {
			r.TempMinima = d.TempMin
		}
		if d.TempMax > r.TempMaxima {
			r.TempMaxima = d.TempMax
		}
		if d.VentoKmh > r.VentoMaximoKmh {
			r.VentoMaximoKmh = d.VentoKmh
		}
		x := float64(i)
		sx += x
		sy += media
		sxx += x * x
		sxy += x * media
		if d.TempMax >= 35 {
			r.Alertas = append(r.Alertas, fmt.Sprintf("%s: calor forte (máx. %.1f °C) — hidrate-se e evite sol do meio-dia", d.Data, d.TempMax))
		}
		if d.TempMin <= 5 {
			r.Alertas = append(r.Alertas, fmt.Sprintf("%s: frio intenso (mín. %.1f °C) — risco de geada em áreas baixas", d.Data, d.TempMin))
		}
		if d.ChuvaMM >= 25 {
			r.Alertas = append(r.Alertas, fmt.Sprintf("%s: %s (%.1f mm)", d.Data, ClassificaChuva(d.ChuvaMM), d.ChuvaMM))
		}
		if d.VentoKmh >= 60 {
			r.Alertas = append(r.Alertas, fmt.Sprintf("%s: vento forte (%.0f km/h) — cuidado com objetos soltos e árvores", d.Data, d.VentoKmh))
		}
		if d.Umidade < 30 {
			r.Alertas = append(r.Alertas, fmt.Sprintf("%s: umidade baixa (%.0f%%) — beba água e umidifique o ambiente", d.Data, d.Umidade))
		}
	}
	nd := float64(len(dias))
	r.TempMedia = arredonda(somaMedia / nd)
	r.AmplitudeMedia = arredonda(somaAmp / nd)
	r.UmidadeMedia = arredonda(somaUmidade / nd)
	r.ChuvaTotalMM = arredonda(r.ChuvaTotalMM)
	den := nd*sxx - sx*sx
	if den != 0 {
		r.TendenciaGraus = arredonda((nd*sxy - sx*sy) / den)
	}
	ultimo := dias[len(dias)-1]
	r.PrevisaoProximo = arredonda((ultimo.TempMin+ultimo.TempMax)/2 + r.TendenciaGraus)
	switch {
	case r.TendenciaGraus >= 0.5:
		r.Leitura = "tendência de aquecimento no período"
	case r.TendenciaGraus <= -0.5:
		r.Leitura = "tendência de resfriamento no período (cara de frente fria passando)"
	default:
		r.Leitura = "temperaturas estáveis no período"
	}
	if len(r.Alertas) == 0 {
		r.Alertas = append(r.Alertas, "nenhum alerta no período")
	}
	return r, nil
}
