package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha máximas/mínimas e chuva da demo (determinístico).
func GraficoSVG() string {
	e := DadosDemo()
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 420" role="img" aria-label="Temperaturas e chuva da semana fictícia">` + "\n")
	b.WriteString(`<rect width="880" height="420" fill="#07101f"/><text x="40" y="44" font-family="sans-serif" font-size="24" font-weight="700" fill="#eaf4ff">ARA 188 · semana fictícia em Vale do Sol</text>` + "\n")
	b.WriteString(`<text x="40" y="72" font-family="sans-serif" font-size="15" fill="#9db8d6">barras azuis = chuva (mm) · linha laranja = máxima · linha celeste = mínima</text>` + "\n")
	// grade 10..40 °C -> y 340..110
	for t := 10; t <= 40; t += 10 {
		y := 340 - (t-10)*230/30
		b.WriteString(fmt.Sprintf(`<line x1="70" y1="%d" x2="840" y2="%d" stroke="#1d3352"/><text x="34" y="%d" font-family="sans-serif" font-size="13" fill="#9db8d6">%d°</text>`+"\n", y, y, y+4, t))
	}
	pontosMax, pontosMin := "", ""
	for i, d := range e.Dias {
		x := 120 + i*110
		altChuva := int(d.ChuvaMM * 5)
		b.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="46" height="%d" rx="8" fill="#2f7fe0" opacity="0.75"/>`+"\n", x-23, 340-altChuva, altChuva))
		yMax := 340 - int((d.TempMax-10)*230/30)
		yMin := 340 - int((d.TempMin-10)*230/30)
		pontosMax += fmt.Sprintf("%d,%d ", x, yMax)
		pontosMin += fmt.Sprintf("%d,%d ", x, yMin)
		b.WriteString(fmt.Sprintf(`<circle cx="%d" cy="%d" r="6" fill="#ffb35c"/><circle cx="%d" cy="%d" r="6" fill="#7fd4ff"/>`+"\n", x, yMax, x, yMin))
		b.WriteString(fmt.Sprintf(`<text x="%d" y="368" text-anchor="middle" font-family="sans-serif" font-size="14" fill="#cfe4fb">%s</text>`+"\n", x, d.Data[8:]+"/"+d.Data[5:7]))
		b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" text-anchor="middle" font-family="sans-serif" font-size="13" font-weight="700" fill="#ffb35c">%.0f°</text>`+"\n", x, yMax-14, d.TempMax))
	}
	b.WriteString(fmt.Sprintf(`<polyline points="%s" fill="none" stroke="#ffb35c" stroke-width="3"/><polyline points="%s" fill="none" stroke="#7fd4ff" stroke-width="3"/>`+"\n", strings.TrimSpace(pontosMax), strings.TrimSpace(pontosMin)))
	b.WriteString("</svg>\n")
	return b.String()
}
