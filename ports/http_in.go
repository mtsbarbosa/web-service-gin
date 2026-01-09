package ports

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/samber/lo"

	"github.com/google/uuid"
)

type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title" binding:"required"`
	Artist string  `json:"artist" binding:"required"`
	Price  float64 `json:"price" binding:"required"`
}

var albums = []album{
	{ID: "550e8400-e29b-41d4-a716-446655440000", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
	{ID: "7c9e6679-7425-40de-944b-e07fc1f90ae7", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
	{ID: "a1b2c3d4-e5f6-4789-a012-3456789abcde", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
}

// GetAlbums responds with the list of all albums as JSON.
func GetAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

// PostAlbums adds an album from JSON received in the request body.
func PostAlbums(c *gin.Context) {
	var newAlbum album

	// Call BindJSON to bind the received JSON to
	// newAlbum.
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	newAlbum.ID = uuid.New().String()

	// Add the new album to the slice.
	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

func GetAlbumById(c *gin.Context) {
	id := c.Param("id")
	found, ok := lo.Find(albums, func(a album) bool {
		return a.ID == id
	})
	if ok {
		c.IndentedJSON(http.StatusOK, found)
		return
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

func PutAlbumById(c *gin.Context) {
	var toUpdate album

	id := c.Param("id")
	_, index, ok := lo.FindIndexOf(albums, func(a album) bool {
		return a.ID == id
	})
	if ok {
		// Bind JSON from request body to toUpdate
		if err := c.BindJSON(&toUpdate); err != nil {
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Set the ID from the URL path (not from body)
		toUpdate.ID = id
		albums[index] = toUpdate

		c.IndentedJSON(http.StatusOK, toUpdate)
		return
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

func DeleteAlbumById(c *gin.Context) {
	id := c.Param("id")
	currentLength := len(albums)
	filtered := lo.Filter(albums, func(a album, index int) bool {
		return a.ID != id
	})
	if currentLength > len(filtered) {
		albums = filtered

		c.IndentedJSON(http.StatusNoContent, nil)
		return
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

func SetupRoutes(router *gin.Engine) {
	router.GET("/albums", GetAlbums)
	router.GET("/albums/:id", GetAlbumById)
	router.POST("/albums", PostAlbums)
	router.PUT("/albums/:id", PutAlbumById)
	router.DELETE("/albums/:id", DeleteAlbumById)
}
