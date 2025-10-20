package controllers

import (
	"database/sql"
	"net/http"
	"laundry-backend/config"
	"laundry-backend/models"

	"github.com/gin-gonic/gin"
)

func CreateOrder(c *gin.Context) {
	var order models.Order

	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	var price float64
	err := config.DB.QueryRow("SELECT price FROM services WHERE id = $1", order.ServiceID).Scan(&price)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Layanan tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	order.TotalPrice = float64(order.Quantity) * price

	query := `
		INSERT INTO orders (customer_name, service_id, quantity, total_price)
		VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	err = config.DB.QueryRow(query, order.CustomerName, order.ServiceID, order.Quantity, order.TotalPrice).Scan(&order.ID, &order.CreatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat pesanan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pesanan berhasil dibuat", "order": order})
}

func GetAllOrders(c *gin.Context) {
	rows, err := config.DB.Query(`
		SELECT o.id, o.customer_name, s.name AS service_name, o.quantity, o.total_price, o.created_at
		FROM orders o
		JOIN services s ON o.service_id = s.id
		ORDER BY o.created_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data pesanan"})
		return
	}
	defer rows.Close()

	var orders []gin.H

	for rows.Next() {
		var order gin.H
		var id, quantity int
		var customerName, serviceName, createdAt string
		var totalPrice float64

		err := rows.Scan(&id, &customerName, &serviceName, &quantity, &totalPrice, &createdAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca data pesanan"})
			return
		}

		order = gin.H{
			"id":             id,
			"customer_name":  customerName,
			"service_name":   serviceName,
			"quantity":       quantity,
			"total_price":    totalPrice,
			"created_at":     createdAt,
		}
		orders = append(orders, order)
	}

	c.JSON(http.StatusOK, orders)
}

func UpdateOrder(c *gin.Context) {
	id := c.Param("id")
	var order models.Order

	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	query := `
		UPDATE orders SET customer_name=$1, service_id=$2, quantity=$3, total_price=$4
		WHERE id=$5`
	result, err := config.DB.Exec(query, order.CustomerName, order.ServiceID, order.Quantity, order.TotalPrice, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate pesanan"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pesanan berhasil diperbarui"})
}

func DeleteOrder(c *gin.Context) {
	id := c.Param("id")

	result, err := config.DB.Exec("DELETE FROM orders WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus pesanan"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pesanan berhasil dihapus"})
}
