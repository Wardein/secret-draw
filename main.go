package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type person struct {
	PasswordHash string
	Assigned     string
}

var people map[string]person

func AddPerson(name string, password string) error {

	if _, exists := people[name]; exists {
		return fmt.Errorf("name '%s' existiert bereits", name)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("konnte Passwort nicht hashen: %v", err)
	}

	people[name] = person{PasswordHash: string(hash),
		Assigned: name}
	//assigne own name, names have to be shuffled later
	return nil
}

func ExistPerson(name string) bool {
	_, exists := people[name]
	return exists
}

func ShowAssigned(name string, password string) (string, error) {
	p, exists := people[name]
	if !exists {
		return "", fmt.Errorf("Login nicht erfolgreich: Name nicht gefunden")
	}

	err := bcrypt.CompareHashAndPassword([]byte(p.PasswordHash), []byte(password))
	if err != nil {
		return "", err
	}
	return p.Assigned, nil
}

func handleShowAssigned(w http.ResponseWriter, r *http.Request) {
	// CORS, falls HTML extern geöffnet wird
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	name := r.URL.Query().Get("name")
	password := r.URL.Query().Get("password")

	assigned, err := ShowAssigned(name, password)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"assigned": assigned,
	})
}

func ShuffleNames(data people)

func main() {

	people = make(p)

	// Beispiel-Daten einfügen
	AddPerson("Anna", "1234")
	AddPerson("Ben", "abcd")
	AddPerson("Clara", "zz99")

	// API Endpunkt
	http.HandleFunc("/showAssigned", handleShowAssigned)

	// Statische HTML-Datei
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	log.Println("Server läuft unter http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
