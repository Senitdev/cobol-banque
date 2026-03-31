🏦 Core Banking Batch System — COBOL × Go API x React
📌 Overview

Ce projet implémente un système bancaire batch inspiré des architectures legacy utilisées en production, combinant :

un moteur de traitement en COBOL
une API REST moderne en Go
dashboard moderne en React

👉 Il démontre l’intégration entre systèmes legacy et technologies modernes.

Il reproduit un cas réel : gestion de comptes clients et traitement de transactions via batch processing.
🎯 Business Context

Dans de nombreuses institutions financières :
les transactions sont enregistrées en temps réel
les calculs (soldes, intérêts, reporting) sont effectués via des jobs batch COBOL

👉 Ce projet simule exactement ce modèle.


⚙️ System Flow
API (Go)
   ↓
transaction.txt (input)
   ↓
COBOL Batch Processing
   ↓
report.txt (output)
   ↓
API JSON Response

🧩 Core Features
🔹 Transaction Processing
dépôt (DEPOT)
retrait (RETRAIT)
validation métier (solde suffisant)

if t.Type == "RETRAIT" {
    if solde < t.Amount {
        http.Error(w, "Solde insuffisant", 400)
        return
    }
}

🔹 Batch Computation (COBOL)

IF WS-TYPE = "DEPOT"
    ADD WS-AMOUNT TO WS-SOLDE
END-IF

IF WS-TYPE = "RETRAIT"
    SUBTRACT WS-AMOUNT FROM WS-SOLDE
END-IF

🔹 File-Based Data Processing
bank-clients.txt → référentiel clients
transaction.txt → journal des opérations
report.txt → état des comptes

| Method | Endpoint           | Description             |
| ------ | ------------------ | ----------------------- |
| POST   | `/transaction`     | Ajouter une transaction |
| POST   | `/process`         | Lancer le batch COBOL   |
| GET    | `/clients`         | Liste des clients       |
| GET    | `/clients/{name}`  | Détail client           |
| GET    | `/clients?name=FA` | Recherche               |


1. React → envoie une transaction (POST /transaction)
2. Go API → écrit dans transaction.txt
3. COBOL → traite les données (batch)
4. report.txt → contient les soldes calculés
5. Go API → expose les résultats (GET /clients)
6. React → affiche les soldes en UI

🧭 Architecture (Visual Diagram)

          ┌───────────────────────┐
          │   React Dashboard     │
          │  (UI / Frontend)      │
          └──────────┬────────────┘
                     │ HTTP (REST)
                     ▼
          ┌───────────────────────┐
          │        Go API         │
          │   (Business Layer)    │
          └──────────┬────────────┘
                     │
        ┌────────────┼────────────┐
        ▼            ▼            ▼
┌────────────┐ ┌────────────┐ ┌────────────┐
│ clients.txt│ │transaction │ │ report.txt │
└──────┬─────┘ └──────┬─────┘ └──────┬─────┘
       │              │              │
       └──────► COBOL Batch ◄───────┘
              (Processing Engine)

Ce projet démontre :

✔ intégration legacy + moderne
✔ architecture inspirée des systèmes bancaires
✔ séparation batch / temps réel
✔ traitement de données à grande échelle
✔ capacité à moderniser du COBOL
