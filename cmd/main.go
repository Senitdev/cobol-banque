package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	http.HandleFunc("/transaction", addTransaction)
	http.HandleFunc("/process", process)
	http.HandleFunc("/clients", getClients)
	http.HandleFunc("/clients/{name}", getClientByName)

	fmt.Println("Serveur démarré sur :8080")

	http.ListenAndServe(":8080", nil)
}

// lancer le batch de cobol
func process(w http.ResponseWriter, r *http.Request) {

	cmd := exec.Command("./cobol/banque-batch.exe")

	err := cmd.Run()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Write([]byte("Batch processed"))
}

// ecrire une transaction dans le fichier
func addTransaction(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var t struct {
		Name   string  `json:"name"`
		Type   string  `json:"type"`
		Amount float64 `json:"amount"`
	}

	err := json.NewDecoder(r.Body).Decode(&t)
	if err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	line := fmt.Sprintf("%s,%s,%.0f\n", strings.ToUpper(t.Name), t.Type, t.Amount)

	f, err := os.OpenFile("./data/transaction.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		http.Error(w, "File error", 500)
		return
	}
	defer f.Close()

	f.WriteString(line)

	w.Write([]byte("Transaction added"))
}

// Lit un client et afficher son solde
func getClients(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	file, err := os.Open("./data/report.txt")
	if err != nil {
		http.Error(w, "Cannot read report", 500)
		return
	}
	defer file.Close()

	var result []map[string]string

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		if len(line) < 20 {
			continue
		}

		name := strings.TrimSpace(line[:20])
		solde := strings.TrimSpace(line[20:])

		result = append(result, map[string]string{
			"name":  name,
			"solde": solde,
		})
	}

	json.NewEncoder(w).Encode(result)
}

// Recherche client par nom

func getClientByName(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	// récupérer le nom dans l'URL
	nameParam := strings.TrimPrefix(r.URL.Path, "/clients/")
	nameParam = strings.ToUpper(strings.TrimSpace(nameParam))

	// vérifier si vide
	if nameParam == "" {
		http.Error(w, "Client name is required", 400)
		return
	}

	file, err := os.Open("./data/report.txt")
	if err != nil {
		http.Error(w, "Cannot read report", 500)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {

		line := scanner.Text()

		if len(line) < 20 {
			continue
		}

		name := strings.TrimSpace(line[:20])
		solde := strings.TrimSpace(line[20:])

		if name == nameParam {

			result := map[string]string{
				"name":  name,
				"solde": solde,
			}

			json.NewEncoder(w).Encode(result)
			return
		}
	}

	// vérifier erreur scanner
	if err := scanner.Err(); err != nil {
		http.Error(w, "Error reading file", 500)
		return
	}

	http.Error(w, "Client not found", 404)
}

// on recupere le solde
func getSolde(name string) float64 {
	file, err := os.Open("./data/report.txt")
	if err != nil {
		return 0
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	name = strings.ToUpper(name)

	for scanner.Scan() {
		line := scanner.Text()

		if len(line) < 20 {
			continue
		}

		n := strings.TrimSpace(line[:20])
		s := strings.TrimSpace(line[20:])

		if n == name {
			val, _ := strconv.ParseFloat(s, 64)
			return val
		}
	}
	return 0
}

// on verifie si le client existe
func clientExists(name string) bool {

	file, err := os.Open("./data/bank-clients.txt")
	if err != nil {
		return false
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	name = strings.ToUpper(name)

	for scanner.Scan() {
		if strings.TrimSpace(strings.ToUpper(scanner.Text())) == name {
			return true
		}
	}
	return false
}

// on cree client si le client n'existe pas
func createClient(name string) {

	f, _ := os.OpenFile("./data/bank-clients.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer f.Close()

	f.WriteString(strings.ToUpper(name) + "\n")
}

// add transaction V2
func addTransactionv2(w http.ResponseWriter, r *http.Request) {
	var t struct {
		Name   string  `json:"name"`
		Type   string  `json:"type"`
		Amount float64 `json:"amount"`
	}

	err := json.NewDecoder(r.Body).Decode(&t)
	if err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	name := strings.ToUpper(strings.TrimSpace(t.Name))

	// vérifier client
	if !clientExists(name) {
		createClient(name)
	}
	if t.Type != "DEPOT" && t.Type != "RETRAIT" {
		http.Error(w, "Transaction non prise en charge", 400)
		return
	}
	// vérifier solde si retrait
	if t.Type == "RETRAIT" {

		solde := getSolde(name)

		if solde < t.Amount {
			http.Error(w, "Solde insuffisant", 400)
			return
		}
	}

	// écrire transaction (nouvelle ligne ✔️)
	line := fmt.Sprintf("%s,%s,%.0f\n", name, t.Type, t.Amount)

	f, err := os.OpenFile("./data/transaction.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		http.Error(w, "File error", 500)
		return
	}
	defer f.Close()

	_, err = f.WriteString(line)
	if err != nil {
		http.Error(w, "Write error", 500)
		return
	}

	w.Write([]byte("Transaction added"))
	cmd := exec.Command("./cobol/banque-batch.exe")
	cmd.Run()
}
