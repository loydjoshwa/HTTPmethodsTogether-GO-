package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type User struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

var users []User

func handleuser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	switch r.Method {
	case "GET":
		json.NewEncoder(w).Encode(users)
	case "POST":
		var newuser User
		if err := json.NewDecoder(r.Body).Decode(&newuser); err != nil {
			http.Error(w, "invalid code", http.StatusBadRequest)
			return
		}
		users = append(users, newuser)
		json.NewEncoder(w).Encode(newuser)

	case "PUT":
      var updateduser User
	  if err:=json.NewDecoder(r.Body).Decode(&updateduser);err!=nil {
		http.Error(w,"invalid code",http.StatusBadRequest)
		return
	  }
	  for i,user:=range users{
		if user.Id==updateduser.Id{
			users[i]=updateduser
			json.NewEncoder(w).Encode(updateduser)
			return
		}
	  }
	  http.Error(w,"user not found",http.StatusNotFound)

	case "DELETE":
		var del User
	  if err:=json.NewDecoder(r.Body).Decode(&del);err!=nil {
		http.Error(w,"invalid code",http.StatusBadRequest)
		return
	  }
	  for i, user := range users {
		if user.Id==del.Id{
			users = append(users[:i],users[i+1:]... )
			json.NewEncoder(w).Encode(map[string]string{"message":"user deleted"})
			return
		}
	  }
	   http.Error(w,"user not found",http.StatusNotFound)
	default:
		http.Error(w,"invalid method",http.StatusNotFound)
	}
}
func main() {
	
	http.HandleFunc("/user",handleuser)
	fmt.Println("http://localhost:8080")
	http.ListenAndServe(":8080",nil)
}
