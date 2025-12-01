package controllers

import (
	"errors"
	"net/http"
	"restful-api-go/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

type ProductHandler struct {
	db *gorm.DB
}

func NewProductHandler(db *gorm.DB) *ProductHandler {
	return &ProductHandler{db: db}
}


// type validate product input
type ValidateProductInput struct {
	Nama          string `json:"nama" binding:"required"`
	Harga         int    `json:"harga" binding:"required"`
	Jenis         string `json:"jenis" binding:"required"`
	TanggalMasuk  string `json:"tanggal_masuk" binding:"required"`
	TanggalKeluar string `json:"tanggal_keluar" binding:"required"`
	Foto          string `json:"foto" binding:"required"`
	Stok          int    `json:"stok" binding:"required"`
}

//type error message
type ErrorMsg struct{
	Field string `json:"field"`
	Message string `json:"message"`
}

// function get error message
func GetErrorMsg(fe validator.FieldError) string {
	switch fe.Tag(){
	case "required":
		return "This field is Required"
	}
	return "Unknow error"
}

func FindProduct(c *gin.Context){
	var product []models.Product
	models.DB.Find(&product)

	c.JSON(200, gin.H{
		"status": 200,
		"message": "List data product",
		"data": product,
	})
}

// post product
func PostProduct(c *gin.Context){
	var input ValidateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			out := make([]ErrorMsg, len(ve))
			for i, fe := range ve {
				out[i] = ErrorMsg{fe.Field(), GetErrorMsg(fe)}
			}
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"errors": out})
		}
		return
	}
	//create post product
	tanggalMasuk, err := time.Parse("2006-01-02", input.TanggalMasuk)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid TanggalMasuk format, use YYYY-MM-DD"})
		return
	}
	tanggalKeluar, err := time.Parse("2006-01-02", input.TanggalKeluar)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid TanggalKeluar format, use YYYY-MM-DD"})
		return
	}
	
	product := models.Product{
		Nama: input.Nama,
		Harga: input.Harga,
		Jenis: input.Jenis,
		TanggalMasuk: tanggalMasuk, 
		TanggalKeluar: tanggalKeluar,
		Foto: input.Foto,
		Stok: input.Stok,
	}	
	models.DB.Create(&product)

	//return response json
	c.JSON(201, gin.H{
		"status": 200,
		"message": "Post Product Created Successfully",
		"data":    product,
	})
}

// get product by id
func FindProductById(c *gin.Context) {
	var product models.Product
	if err := models.DB.Where("id = ?", c.Param("id")).First(&product).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"eror": "Record not found!"})
		return
	}

	c.JSON(200, gin.H{
		"status": 200,
		"message": "Detail Data Product By ID : " + c.Param("id"),
		"data":    product,
	})
}

//Update product
func UpdateProduct(c *gin.Context) {
	var product models.Product
	if err := models.DB.Where("id = ?", c.Param("id")).First(&product).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Record not found!"})
		return
	}

	//validate input
	var input ValidateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			out := make([]ErrorMsg, len(ve))
			for i, fe := range ve {
				out[i] = ErrorMsg{fe.Field(), GetErrorMsg(fe)}
			}
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"errors": out})
		}
		return
	}

	//update post
	models.DB.Model(&product).Updates(input)

	c.JSON(200, gin.H{
		"status": 200,
		"message": "Post Updated Successfully",
		"data":    product,
	})
}

//Delete Product
func DeleteProduct(c *gin.Context) {
	var product models.Product
	if err := models.DB.Where("id = ?", c.Param("id")).First(&product).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Record not found!"})
		return
	}

	//delete post
	models.DB.Delete(&product)

	c.JSON(200, gin.H{
		"status": 200,
		"message": "Post Deleted Successfully",
	})
}

// Handler method for rendering products HTML page
func RenderProductsPage(c *gin.Context) {
    var products []models.Product
    models.DB.Find(&products)
    c.HTML(http.StatusOK, "products.html", gin.H{
        "products": products,
    })
}
