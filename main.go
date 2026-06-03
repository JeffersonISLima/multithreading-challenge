package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type BrasilAPIResponse struct {
	CEP          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
	Service      string `json:"service"`
}

type ViaCEPResponse struct {
	CEP         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	UF          string `json:"uf"`
	DDD         string `json:"ddd"`
}

type Result struct {
	Source string
	CEP    string
	Rua    string
	Bairro string
	Cidade string
	Estado string
}

func fetchBrasilAPI(cep string, ch chan<- Result) {
	url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)
	resp, err := http.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	var data BrasilAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return
	}

	ch <- Result{
		Source: "BrasilAPI",
		CEP:    data.CEP,
		Rua:    data.Street,
		Bairro: data.Neighborhood,
		Cidade: data.City,
		Estado: data.State,
	}
}

func fetchViaCEP(cep string, ch chan<- Result) {
	url := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)
	resp, err := http.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	var data ViaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return
	}

	ch <- Result{
		Source: "ViaCEP",
		CEP:    data.CEP,
		Rua:    data.Logradouro,
		Bairro: data.Bairro,
		Cidade: data.Localidade,
		Estado: data.UF,
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run main.go <CEP>")
		fmt.Fprintln(os.Stderr, "Example: go run main.go 01310100")
		os.Exit(1)
	}

	cep := os.Args[1]

	// Buffer size 2: ensures that the losing goroutine can send to the channel without blocking after the select has already returned
	ch := make(chan Result, 2)

	go fetchBrasilAPI(cep, ch)
	go fetchViaCEP(cep, ch)

	select {
	case result := <-ch:
		fmt.Printf("API vencedora: %s\n", result.Source)
		fmt.Printf("CEP:           %s\n", result.CEP)
		fmt.Printf("Logradouro:    %s\n", result.Rua)
		fmt.Printf("Bairro:        %s\n", result.Bairro)
		fmt.Printf("Cidade:        %s\n", result.Cidade)
		fmt.Printf("Estado:        %s\n", result.Estado)
	case <-time.After(1 * time.Second):
		fmt.Fprintln(os.Stderr, "Erro: timeout - nenhuma API respondeu dentro de 1 segundo.")
		os.Exit(1)
	}
}
