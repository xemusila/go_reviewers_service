package main

import (
    "encoding/json"
    "net/http"
)

func writeError(w http.ResponseWriter, code string, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := ErrorResponse{
		Error: ErrorBody{
			Code: code,
			Message: message,
		},
	}

	_ = json.NewEncoder(w).Encode(resp)
}

type TeamResponse struct {
    Team *Team `json:"team"`
}

type UserResponse struct {
    User *User `json:"user"`
}

func addTeamHandler(w http.ResponseWriter, r *http.Request) {
    var team Team
    if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
        writeError(w, ErrNotFound, "invalid json", http.StatusBadRequest)
        return
    }

    if err := teamStore.CreateTeam(&team); err != nil {
        writeError(w, ErrTeamExists, "team_name already exists", http.StatusBadRequest)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(TeamResponse{Team: &team})
}

func getTeamHandler(w http.ResponseWriter, r *http.Request) {
    name := r.URL.Query().Get("name")
    if name == "" {
        writeError(w, ErrNotFound, "name is required", http.StatusBadRequest)
        return
    }

    team, err := teamStore.TeamGet(name)

    if err != nil {
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(TeamResponse{Team: team})
}

func UserSetIsActiveHandler(w http.ResponseWriter, r *http.Request) {
    var userRequest SetUserIsActiveRequest
    if err := json.NewDecoder(r.Body).Decode(&userRequest); err != nil {
        writeError(w, ErrNotFound, "invalid json", http.StatusBadRequest)
        return
    }

    user, err := teamStore.UserSetIsActive(&userRequest)
    if err != nil {
        writeError(w, ErrNotFound, "user not found", http.StatusNotFound)
        return
    }


    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(UserResponse{User: user})
}

func CreatePullRequest(w http.ResponseWriter, r *http.Request) {
    
}