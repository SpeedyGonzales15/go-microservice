package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/SpeedyGonzales15/go-microservice/models"
	"github.com/SpeedyGonzales15/go-microservice/services"
	"github.com/SpeedyGonzales15/go-microservice/utils"

	"github.com/gorilla/mux"
)

var userService = services.NewUserService()

func GetUsersHandler(w http.ResponseWriter, r *http.Request) {
	users := userService.GetAllUsers()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func GetUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := userService.GetUser(id)
	if err != nil {
		if err == services.ErrUserNotFound {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var userReq models.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&userReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user, err := userService.CreateUser(userReq)
	if err != nil {
		if err == services.ErrInvalidEmail {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Log user action
	go utils.LogUserAction("CREATE", user.ID, user.Name)

	go utils.SendNotification("User created", user.Email)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var userReq models.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&userReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user, err := userService.UpdateUser(id, userReq)
	if err != nil {
		if err == services.ErrUserNotFound {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else if err == services.ErrInvalidEmail {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	go utils.LogUserAction("UPDATE", user.ID, user.Name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	err = userService.DeleteUser(id)
	if err != nil {
		if err == services.ErrUserNotFound {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	go utils.LogUserAction("DELETE", id, "")

	w.WriteHeader(http.StatusNoContent)
}
