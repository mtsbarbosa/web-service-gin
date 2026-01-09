package http_in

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

func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

func postAlbums(c *gin.Context) {
	var newAlbum album

	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	newAlbum.ID = uuid.New().String()

	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

func getAlbumById(c *gin.Context) {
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

func putAlbumById(c *gin.Context) {
	var toUpdate album

	id := c.Param("id")
	_, index, ok := lo.FindIndexOf(albums, func(a album) bool {
		return a.ID == id
	})
	if ok {
		if err := c.BindJSON(&toUpdate); err != nil {
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		toUpdate.ID = id
		albums[index] = toUpdate

		c.IndentedJSON(http.StatusOK, toUpdate)
		return
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

func deleteAlbumById(c *gin.Context) {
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

func SetupAlbumRoutes(router *gin.Engine) {
	router.GET("/albums", getAlbums)
	router.GET("/albums/:id", getAlbumById)
	router.POST("/albums", postAlbums)
	router.PUT("/albums/:id", putAlbumById)
	router.DELETE("/albums/:id", deleteAlbumById)
}
