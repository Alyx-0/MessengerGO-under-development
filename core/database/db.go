package database

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
)

func ConnectDB(dbname string) *sql.DB{
	defaultDB, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=3562 sslmode=disable")
    if err != nil{
        fmt.Println("SQL.OPEN MAIN ERROR")
        return nil
    }else{
        fmt.Println("SQL.OPEN MAIN SUCCESS")
        defer defaultDB.Close()
    }
    createDB(defaultDB, dbname)
    db, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=3562 dbname=" + dbname + " sslmode=disable")
    if err != nil{
        fmt.Println("SQL.OPEN SECOND ERROR")
        return nil
    }else{
        fmt.Println("SQL.OPEN SECOND SUCCESS")
        defer defaultDB.Close()
    }
	createTables(db)
	return db
}
func createDB(db *sql.DB, dbname string){
    var db_exists bool
    err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)", dbname).Scan(&db_exists)
    if !db_exists{
        db.Exec("CREATE DATABASE " + dbname)
    }
    if err!=nil{
        fmt.Println("Create DB error")
    } else{
        fmt.Println("Create DB SUCCESS")
    }
}
func createTables(db *sql.DB) {
    _, err := db.Exec(`
        CREATE TABLE IF NOT EXISTS users (
            id SERIAL PRIMARY KEY,
            username VARCHAR(100) UNIQUE NOT NULL,
            password VARCHAR(255) NOT NULL
        )
    `)
    if err!=nil{
        fmt.Println("Create Tables error")
    }else{
        fmt.Println("Create Tables SUCCESS")
    }
}
func CreateUser(db *sql.DB, username, password string){
	_, err := db.Exec("INSERT INTO users (username, password) VALUES ($1, $2)", username, password)
    if err!=nil{
        fmt.Println("Create User error")
    }else{
        fmt.Println("Create User SUCCESS")
    }
}
func GetUsers(db *sql.DB) []User{
    rows, err := db.Query("SELECT * FROM users")
    if err!=nil{
        fmt.Println("Get User error")
    }else{
        fmt.Println("Get User SUCCESS")
    }
    defer rows.Close()
    var users []User
    for rows.Next(){
        var user User
        rows.Scan(&user.ID, &user.Username, &user.Password)
        users = append(users, user)
    }
    return users
}