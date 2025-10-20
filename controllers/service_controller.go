package controllers

import (
	"database/sql"
	"net/http"
	"laundry-backend/config"
	"laundry-backend/models"

	"github.com/gin-gonic/gin"
)

func CreateService(c *gin.Context) {
	var newService models.Service

	if err := c.ShouldBindJSON(&newService); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	query := `INSERT INTO services (name, price, description) VALUES ($1, $2, $3) RETURNING id`
	err := config.DB.QueryRow(query, newService.Name, newService.Price, newService.Description).Scan(&newService.ID)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan data"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil ditambahkan",
		"service": newService,
	})
}

func GetAllServices(c *gin.Context) {
	rows, err := config.DB.Query("SELECT id, name, price, description FROM services")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data layanan"})
		return
	}
	defer rows.Close()

	var services []models.Service

	for rows.Next() {
		var s models.Service
		if err := rows.Scan(&s.ID, &s.Name, &s.Price, &s.Description); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca data layanan"})
			return
		}
		services = append(services, s)
	}

	c.JSON(http.StatusOK, services)
}

func UpdateService(c *gin.Context) {
	id := c.Param("id")

	var service models.Service
	if err := c.ShouldBindJSON(&service); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	query := `UPDATE services SET name=$1, price=$2, description=$3 WHERE id=$4`
	result, err := config.DB.Exec(query, service.Name, service.Price, service.Description, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate data layanan"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Layanan tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil diperbarui",
		"service": service,
	})
}

func DeleteService(c *gin.Context) {
	id := c.Param("id")

	query := `DELETE FROM services WHERE id = $1`
	result, err := config.DB.Exec(query, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus layanan"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Layanan tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Layanan berhasil dihapus"})
}

