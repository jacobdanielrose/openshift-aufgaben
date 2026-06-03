package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

// album represents data about a record album.
type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

var db *sql.DB

func main() {
	// Initialize database connection
	var err error
	db, err = initDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Create table if it doesn't exist
	err = createTable()
	if err != nil {
		log.Fatal("Failed to create table:", err)
	}

	router := gin.Default()

	// Serve the static HTML file from /static directory
	router.GET("/", func(c *gin.Context) {
		c.File("/static/index.html")
	})

	// API endpoints
	router.GET("/albums", func(c *gin.Context) {
		if c.Query("maxPrice") != "" {
			getAlbumsMaxPrice(c)
		} else {
			getAlbums(c)
		}
	})
	router.GET("/albums/:id", getAlbumByID)
	router.POST("/albums", postAlbums)

	err = router.Run(":8080")
	if err != nil {
		log.Fatal("Unable to start router:", err)
	}
}

// initDB initializes the database connection using environment variables
func initDB() (*sql.DB, error) {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	// Set defaults if not provided
	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "5432"
	}
	if user == "" {
		user = "postgres"
	}
	if dbname == "" {
		dbname = "albumdb"
	}

	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	log.Println("Successfully connected to database!")
	return db, nil
}

// createTable creates the albums table if it doesn't exist
func createTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS albums (
		id VARCHAR(50) PRIMARY KEY,
		title VARCHAR(200) NOT NULL,
		artist VARCHAR(200) NOT NULL,
		price DECIMAL(10, 2) NOT NULL
	)`

	_, err := db.Exec(query)
	if err != nil {
		return err
	}

	// Insert seed data if table is empty
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM albums").Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		seedData := []album{
			{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
			{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
			{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
		}

		for _, a := range seedData {
			_, err = db.Exec("INSERT INTO albums (id, title, artist, price) VALUES ($1, $2, $3, $4)",
				a.ID, a.Title, a.Artist, a.Price)
			if err != nil {
				log.Printf("Warning: Failed to insert seed data: %v", err)
			}
		}
		log.Println("Seed data inserted successfully")
	}

	return nil
}

// getAlbums responds with the list of all albums as JSON.
func getAlbums(c *gin.Context) {
	rows, err := db.Query("SELECT id, title, artist, price FROM albums")
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "error querying database"})
		return
	}
	defer rows.Close()

	var albums []album
	for rows.Next() {
		var a album
		if err := rows.Scan(&a.ID, &a.Title, &a.Artist, &a.Price); err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "error scanning results"})
			return
		}
		albums = append(albums, a)
	}

	c.IndentedJSON(http.StatusOK, albums)
}

// postAlbums adds an album from JSON received in the request body.
func postAlbums(c *gin.Context) {
	var newAlbum album

	if err := c.BindJSON(&newAlbum); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}

	_, err := db.Exec("INSERT INTO albums (id, title, artist, price) VALUES ($1, $2, $3, $4)",
		newAlbum.ID, newAlbum.Title, newAlbum.Artist, newAlbum.Price)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "error inserting album"})
		return
	}

	c.IndentedJSON(http.StatusCreated, newAlbum)
}

// getAlbumByID locates the album whose ID value matches the id parameter.
func getAlbumByID(c *gin.Context) {
	id := c.Param("id")

	var a album
	err := db.QueryRow("SELECT id, title, artist, price FROM albums WHERE id = $1", id).
		Scan(&a.ID, &a.Title, &a.Artist, &a.Price)

	if err == sql.ErrNoRows {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
		return
	} else if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "error querying database"})
		return
	}

	c.IndentedJSON(http.StatusOK, a)
}

// getAlbumsMaxPrice responds with albums with a price less than or equal to the given param.
func getAlbumsMaxPrice(c *gin.Context) {
	maxPrice, err := strconv.ParseFloat(c.Query("maxPrice"), 64)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "query must be a number"})
		return
	}

	rows, err := db.Query("SELECT id, title, artist, price FROM albums WHERE price <= $1", maxPrice)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "error querying database"})
		return
	}
	defer rows.Close()

	var matches []album
	for rows.Next() {
		var a album
		if err := rows.Scan(&a.ID, &a.Title, &a.Artist, &a.Price); err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "error scanning results"})
			return
		}
		matches = append(matches, a)
	}

	if len(matches) > 0 {
		c.IndentedJSON(http.StatusOK, matches)
	} else {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "no matches found"})
	}
}

// Made with Bob
