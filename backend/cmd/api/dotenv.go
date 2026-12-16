package main

import (
	"bufio"
	"errors"
	"io/fs"
	"os"
	"strings"
)

// arquivosEnv são procurados na pasta atual e na raiz do monorepo (quando a
// API roda de dentro de backend/). O primeiro que existir é carregado.
var arquivosEnv = []string{".env", "../.env"}

// carregarEnv lê o .env da raiz do projeto, se houver. Variáveis que já
// existem no ambiente têm prioridade (no Docker e no servidor, por exemplo).
// Devolve o caminho carregado, ou "" se não achou nenhum.
func carregarEnv() (string, error) {
	for _, caminho := range arquivosEnv {
		arquivo, err := os.Open(caminho)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		defer arquivo.Close()
		for nome, valor := range lerLinhasEnv(bufio.NewScanner(arquivo)) {
			if _, existe := os.LookupEnv(nome); !existe {
				os.Setenv(nome, valor)
			}
		}
		return caminho, nil
	}
	return "", nil
}

// lerLinhasEnv entende NOME=valor, linhas em branco, comentários (#),
// "export " na frente e valores entre aspas simples ou duplas.
func lerLinhasEnv(leitor *bufio.Scanner) map[string]string {
	vars := map[string]string{}
	for leitor.Scan() {
		linha := strings.TrimSpace(leitor.Text())
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		linha = strings.TrimPrefix(linha, "export ")
		nome, valor, ok := strings.Cut(linha, "=")
		nome = strings.TrimSpace(nome)
		if !ok || nome == "" {
			continue
		}
		valor = strings.TrimSpace(valor)
		if quantidade := len(valor); quantidade >= 2 && (valor[0] == '"' || valor[0] == '\'') && valor[quantidade-1] == valor[0] {
			valor = valor[1 : quantidade-1]
		} else if indice := strings.Index(valor, " #"); indice >= 0 {
			valor = strings.TrimSpace(valor[:indice])
		}
		vars[nome] = valor
	}
	return vars
}
