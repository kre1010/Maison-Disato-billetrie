package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const videoFileName = "VID_20261207_203237_571.mp4"

// PassReservation représente un Disato Pass réservé pour l'événement du 19 juin 2027.
type PassReservation struct {
	ID        string    `json:"id"`
	PassCode  string    `json:"pass_code"`
	FullName  string    `json:"full_name"`
	Email     string    `json:"email"`
	EventName string    `json:"event_name"`
	EventDate string    `json:"event_date"`
	PriceEUR  float64   `json:"price_eur"`
	CreatedAt time.Time `json:"created_at"`
}

type reserveRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
}

type PassStore struct {
	mu     sync.RWMutex
	passes map[string]PassReservation
}

func NewPassStore() *PassStore {
	return &PassStore{
		passes: make(map[string]PassReservation),
	}
}

func (s *PassStore) Create(fullName, email string) (PassReservation, error) {
	id, err := randomHex(6)
	if err != nil {
		return PassReservation{}, err
	}
	codePart, err := randomHex(3)
	if err != nil {
		return PassReservation{}, err
	}

	res := PassReservation{
		ID:        id,
		PassCode:  "DISATO-2027-" + strings.ToUpper(codePart),
		FullName:  strings.TrimSpace(fullName),
		Email:     strings.TrimSpace(strings.ToLower(email)),
		EventName: "Pop-Up Store Maison Disato — Maison Mère, Marseille",
		EventDate: "2027-06-19T13:00:00+02:00",
		PriceEUR:  0.00,
		CreatedAt: time.Now().UTC(),
	}

	s.mu.Lock()
	s.passes[res.ID] = res
	s.mu.Unlock()

	return res, nil
}

func (s *PassStore) List() []PassReservation {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]PassReservation, 0, len(s.passes))
	for _, p := range s.passes {
		out = append(out, p)
	}
	return out
}

func randomHex(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func main() {
	store := NewPassStore()

	// Sert la feuille de style externe si index.html y fait référence
	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		stylePath := findStyleFile()
		if stylePath == "" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, stylePath)
	})

	// Route dédiée à la vidéo de fond en boucle
	http.HandleFunc("/"+videoFileName, func(w http.ResponseWriter, r *http.Request) {
		videoPath := findVideoFile()
		if videoPath == "" {
			http.Error(w, "Vidéo "+videoFileName+" introuvable", http.StatusNotFound)
			return
		}
		http.ServeFile(w, r, videoPath)
	})

	// Dossier optionnel /static/ si tu ranges des médias dedans
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Sert la page HTML uniquement sur la racine "/"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		htmlPath := findHTMLFile()
		if htmlPath == "" {
			http.Error(w, "Fichier HTML introuvable (place ton HTML dans index.html ou templates/index.html)", http.StatusNotFound)
			return
		}
		http.ServeFile(w, r, htmlPath)
	})

	// POST /api/passes -> crée un Disato Pass gratuit
	// GET  /api/passes -> liste les pass réservés
	http.HandleFunc("/api/passes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			passes := store.List()
			writeJSON(w, http.StatusOK, map[string]any{
				"count":  len(passes),
				"passes": passes,
			})

		case http.MethodPost:
			var req reserveRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
				return
			}
			if strings.TrimSpace(req.FullName) == "" || !strings.Contains(req.Email, "@") {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Nom complet et adresse email valide requis"})
				return
			}

			pass, err := store.Create(req.FullName, req.Email)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Erreur lors de la génération du pass"})
				return
			}

			writeJSON(w, http.StatusCreated, pass)

		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		}
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	fmt.Printf("Serveur billetterie Maison Disato démarré sur http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}

func findHTMLFile() string {
	candidates := []string{
		"index.html",
		"templates/index.html",
		"static/index.html",
	}
	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	return ""
}

func findStyleFile() string {
	candidates := []string{
		"style.css",
		"static/style.css",
	}
	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	return ""
}

func findVideoFile() string {
	candidates := []string{
		videoFileName,
		"static/" + videoFileName,
		"videos/" + videoFileName,
	}
	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	return ""
}