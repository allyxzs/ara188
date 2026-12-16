package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

func uso() {
	fmt.Println("ARA 188 · Clima & Tempo " + Versao)
	fmt.Println("Uso:")
	fmt.Println("  ara188 demo                          semana fictícia determinística")
	fmt.Println("  ara188 analisar exemplo/clima.json   resume um período (JSON)")
	fmt.Println("  ara188 fenomeno \"frente fria\"        explica um fenômeno")
	fmt.Println("  ara188 estacao 7                     estação no hemisfério sul")
	fmt.Println("  ara188 grafico assets/grafico.svg    gera o gráfico SVG")
	fmt.Println("  ara188 serve                         http://127.0.0.1:1880")
	fmt.Println("  ara188 --version")
}

func main() {
	if len(os.Args) < 2 {
		uso()
		return
	}
	switch os.Args[1] {
	case "--version", "versao":
		fmt.Println("ara188 " + Versao)
	case "demo":
		fmt.Print(TextoDemo())
	case "analisar":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "informe o arquivo JSON")
			os.Exit(2)
		}
		dados, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var e Entrada
		if err := json.Unmarshal(dados, &e); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(1)
		}
		r, err := Analisa(e)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Print(TextoResumo(r))
	case "fenomeno":
		if len(os.Args) < 3 {
			fmt.Println("Fenômenos conhecidos:")
			for _, nome := range NomesFenomenos() {
				fmt.Println("  -", nome)
			}
			return
		}
		exp, ok := ExplicaFenomeno(os.Args[2])
		if !ok {
			fmt.Fprintln(os.Stderr, "fenômeno não encontrado; rode sem argumento para listar")
			os.Exit(1)
		}
		fmt.Printf("%s: %s\n", os.Args[2], exp)
	case "estacao":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "informe o mês (1-12)")
			os.Exit(2)
		}
		mes, err := strconv.Atoi(os.Args[2])
		if err != nil || mes < 1 || mes > 12 {
			fmt.Fprintln(os.Stderr, "mês deve ser 1-12")
			os.Exit(2)
		}
		fmt.Printf("Mês %d no hemisfério sul: %s\n", mes, Estacao(mes))
	case "grafico":
		destino := "assets/grafico.svg"
		if len(os.Args) > 2 {
			destino = os.Args[2]
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("gráfico escrito em", destino)
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		uso()
		os.Exit(2)
	}
}
