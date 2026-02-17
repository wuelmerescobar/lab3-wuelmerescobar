package handlers

import (
	"fmt"
	"net/http"

	"github.com/wuelmerescobar/lab3-wuelmerescobar/internal/utils"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome! My name is Wuelmer Escobar. My semester project will be creating a Community Library Management System")
}

func AboutHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "I am Wuelmer Escobar, my interests are networking, cybersecurity and system administration")
}

func ContactHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Contact me at: 2009210050@ub.edu.bz and GitHub: wuelmerescobar")
}

func QuoteHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "'Security is not a product, but a process.' - Bruce Schneider")
}

// -------- Lab 3 JSON handlers --------

type Lab3Message struct {
	Text string `json:"text"`
}

func GetDataJSON(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{
		"lab":     3,
		"project": "Library Management System",
		"Genre":   "Thriller",
		"Book":    "The Great Gatsby",
	}
	_ = utils.WriteJSON(w, http.StatusOK, data)
}

func PostDataJSON(w http.ResponseWriter, r *http.Request) {
	var msg Lab3Message

	if err := utils.ReadJSON(r, &msg); err != nil {
		_ = utils.WriteJSON(w, http.StatusBadRequest, map[string]any{
			"error":  "invalid JSON",
			"detail": err.Error(),
		})
		return
	}

	_ = utils.WriteJSON(w, http.StatusOK, map[string]any{
		"received": msg,
	})
}
