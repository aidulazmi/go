package main

import (
    "log"
    "net/http"
    "os"
    "time"

    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
)

var db *gorm.DB

// ======================= MODELS =======================

type Supplier struct {
    SupplierPK   uint   `gorm:"primaryKey;column:SupplierPK" json:"id"`
    SupplierName string `gorm:"column:SupplierName;size:150;not null" json:"name"`
}
func (Supplier) TableName() string { return "master_suppliers" }

type Customer struct {
    CustomerPK   uint   `gorm:"primaryKey;column:CustomerPK" json:"id"`
    CustomerName string `gorm:"column:CustomerName;size:150;not null" json:"name"`
}
func (Customer) TableName() string { return "master_customers" }

type Product struct {
    ProductPK   uint   `gorm:"primaryKey;column:ProductPK" json:"id"`
    ProductName string `gorm:"column:ProductName;size:150;not null" json:"name"`
}
func (Product) TableName() string { return "master_products" }

type Warehouse struct {
    WhsPK   uint   `gorm:"primaryKey;column:WhsPK" json:"id"`
    WhsName string `gorm:"column:WhsName;size:150;not null" json:"name"`
}
func (Warehouse) TableName() string { return "master_warehouses" }

type TrxInHeader struct {
    TrxInPK      uint      `gorm:"primaryKey;column:TrxInPK" json:"id"`
    TrxInNo      string    `gorm:"column:TrxInNo;size:50;unique;not null" json:"trx_in_no"`
    WhsIdf       uint      `gorm:"column:WhsIdf;not null" json:"whs_idf"`
    TrxInDate    time.Time `gorm:"column:TrxInDate;not null" json:"trx_in_date"`
    TrxInSuppIdf uint      `gorm:"column:TrxInSuppIdf;not null" json:"trx_in_supp_idf"`
    TrxInNotes   string    `gorm:"column:TrxInNotes;size:255" json:"trx_in_notes"`

    Details []TrxInDetail `gorm:"foreignKey:TrxInIDF;references:TrxInPK" json:"details"`
}
func (TrxInHeader) TableName() string { return "trx_in_headers" }

type TrxInDetail struct {
    TrxInDPK         uint `gorm:"primaryKey;column:TrxInDPK" json:"id"`
    TrxInIDF         uint `gorm:"column:TrxInIDF;not null" json:"trx_in_idf"`
    TrxInDProductIdf uint `gorm:"column:TrxInDProductIdf;not null" json:"product_id"`
    TrxInDQtyDus     int  `gorm:"column:TrxInDQtyDus;not null" json:"qty_dus"`
    TrxInDQtyPcs     int  `gorm:"column:TrxInDQtyPcs;not null" json:"qty_pcs"`
}
func (TrxInDetail) TableName() string { return "trx_in_details" }

type TrxOutHeader struct {
    TrxOutPK      uint      `gorm:"primaryKey;column:TrxOutPK" json:"id"`
    TrxOutNo      string    `gorm:"column:TrxOutNo;size:50;unique;not null" json:"trx_out_no"`
    WhsIdf        uint      `gorm:"column:WhsIdf;not null" json:"whs_idf"`
    TrxOutDate    time.Time `gorm:"column:TrxOutDate;not null" json:"trx_out_date"`
    TrxOutSuppIdf uint      `gorm:"column:TrxOutSuppIdf;not null" json:"trx_out_supp_idf"`
    TrxOutNotes   string    `gorm:"column:TrxOutNotes;size:255" json:"trx_out_notes"`

    Details []TrxOutDetail `gorm:"foreignKey:TrxOutIDF;references:TrxOutPK" json:"details"`
}
func (TrxOutHeader) TableName() string { return "trx_out_headers" }

type TrxOutDetail struct {
    TrxOutDPK         uint `gorm:"primaryKey;column:TrxOutDPK" json:"id"`
    TrxOutIDF         uint `gorm:"column:TrxOutIDF;not null" json:"trx_out_idf"`
    TrxOutDProductIdf uint `gorm:"column:TrxOutDProductIdf;not null" json:"product_id"`
    TrxOutDQtyDus     int  `gorm:"column:TrxOutDQtyDus;not null" json:"qty_dus"`
    TrxOutDQtyPcs     int  `gorm:"column:TrxOutDQtyPcs;not null" json:"qty_pcs"`
}
func (TrxOutDetail) TableName() string { return "trx_out_details" }

// ======================= DTOs =======================

type TrxInDetailRequest struct {
    ProductID uint `json:"product_id" binding:"required"`
    QtyDus    int  `json:"qty_dus" binding:"required"`
    QtyPcs    int  `json:"qty_pcs" binding:"required"`
}

type CreateTrxInRequest struct {
    TrxInNo      string               `json:"trx_in_no" binding:"required"`
    WhsIdf       uint                 `json:"whs_idf" binding:"required"`
    TrxInDate    string               `json:"trx_in_date" binding:"required"` // "YYYY-MM-DD"
    TrxInSuppIdf uint                 `json:"trx_in_supp_idf" binding:"required"`
    TrxInNotes   string               `json:"trx_in_notes"`
    Details      []TrxInDetailRequest `json:"details" binding:"required,dive"`
}

type TrxOutDetailRequest struct {
    ProductID uint `json:"product_id" binding:"required"`
    QtyDus    int  `json:"qty_dus" binding:"required"`
    QtyPcs    int  `json:"qty_pcs" binding:"required"`
}

type CreateTrxOutRequest struct {
    TrxOutNo      string                `json:"trx_out_no" binding:"required"`
    WhsIdf        uint                  `json:"whs_idf" binding:"required"`
    TrxOutDate    string                `json:"trx_out_date" binding:"required"`
    TrxOutSuppIdf uint                  `json:"trx_out_supp_idf" binding:"required"` // FK ke customer
    TrxOutNotes   string                `json:"trx_out_notes"`
    Details       []TrxOutDetailRequest `json:"details" binding:"required,dive"`
}

// Untuk laporan stok
type StockRow struct {
    Warehouse string `json:"warehouse"`
    Product   string `json:"product"`
    QtyDus    int    `json:"qty_dus"`
    QtyPcs    int    `json:"qty_pcs"`
}

// ======================= DB INIT =======================

func initDB() {
    dsn := os.Getenv("MYSQL_DSN")
    if dsn == "" {
        // contoh: root:password@tcp(127.0.0.1:3306)/warehouse_db?charset=utf8mb4&parseTime=True&loc=Local
        dsn = "root:@tcp(127.0.0.1:3306)/warehouse_db?charset=utf8mb4&parseTime=True&loc=Local"
    }

    var err error
    db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatalf("failed to connect database: %v", err)
    }

    // Kalau mau auto migrate:
    // db.AutoMigrate(&Supplier{}, &Customer{}, &Product{}, &Warehouse{},
    //     &TrxInHeader{}, &TrxInDetail{}, &TrxOutHeader{}, &TrxOutDetail{})
}

// ======================= HANDLERS: MASTERS =======================

func getSuppliers(c *gin.Context) {
    var suppliers []Supplier
    if err := db.Find(&suppliers).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, suppliers)
}

func createSupplier(c *gin.Context) {
    var req Supplier
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := db.Create(&req).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, req)
}

func getSupplier(c *gin.Context) {
    var s Supplier
    if err := db.First(&s, "SupplierPK = ?", c.Param("id")).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "supplier not found"})
        return
    }
    c.JSON(http.StatusOK, s)
}

func updateSupplier(c *gin.Context) {
    var s Supplier
    if err := db.First(&s, "SupplierPK = ?", c.Param("id")).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "supplier not found"})
        return
    }
    var req Supplier
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    s.SupplierName = req.SupplierName
    if err := db.Save(&s).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, s)
}

func deleteSupplier(c *gin.Context) {
    if err := db.Delete(&Supplier{}, "SupplierPK = ?", c.Param("id")).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.Status(http.StatusNoContent)
}

// ---- Customer
func getCustomers(c *gin.Context) {
    var data []Customer
    if err := db.Find(&data).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, data)
}
func createCustomer(c *gin.Context) {
    var req Customer
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := db.Create(&req).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, req)
}

// ---- Product
func getProducts(c *gin.Context) {
    var data []Product
    if err := db.Find(&data).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, data)
}
func createProduct(c *gin.Context) {
    var req Product
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := db.Create(&req).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, req)
}

// ---- Warehouse
func getWarehouses(c *gin.Context) {
    var data []Warehouse
    if err := db.Find(&data).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, data)
}
func createWarehouse(c *gin.Context) {
    var req Warehouse
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := db.Create(&req).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, req)
}

// ======================= HANDLERS: TRX IN =======================

func createTrxIn(c *gin.Context) {
    var req CreateTrxInRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    trxDate, err := time.Parse("2006-01-02", req.TrxInDate)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
        return
    }

    err = db.Transaction(func(tx *gorm.DB) error {
        header := TrxInHeader{
            TrxInNo:      req.TrxInNo,
            WhsIdf:       req.WhsIdf,
            TrxInDate:    trxDate,
            TrxInSuppIdf: req.TrxInSuppIdf,
            TrxInNotes:   req.TrxInNotes,
        }
        if err := tx.Create(&header).Error; err != nil {
            return err
        }

        for _, d := range req.Details {
            det := TrxInDetail{
                TrxInIDF:         header.TrxInPK,
                TrxInDProductIdf: d.ProductID,
                TrxInDQtyDus:     d.QtyDus,
                TrxInDQtyPcs:     d.QtyPcs,
            }
            if err := tx.Create(&det).Error; err != nil {
                return err
            }
        }

        return nil
    })

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"message": "trx in created"})
}

func listTrxIn(c *gin.Context) {
    var headers []TrxInHeader
    if err := db.Preload("Details").Order("TrxInDate desc").Find(&headers).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, headers)
}

func getTrxIn(c *gin.Context) {
    var h TrxInHeader
    if err := db.Preload("Details").First(&h, "TrxInPK = ?", c.Param("id")).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "transaction not found"})
        return
    }
    c.JSON(http.StatusOK, h)
}

func deleteTrxIn(c *gin.Context) {
    if err := db.Delete(&TrxInHeader{}, "TrxInPK = ?", c.Param("id")).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.Status(http.StatusNoContent)
}

// ======================= HANDLERS: TRX OUT =======================

func createTrxOut(c *gin.Context) {
    var req CreateTrxOutRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    trxDate, err := time.Parse("2006-01-02", req.TrxOutDate)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
        return
    }

    err = db.Transaction(func(tx *gorm.DB) error {
        header := TrxOutHeader{
            TrxOutNo:      req.TrxOutNo,
            WhsIdf:        req.WhsIdf,
            TrxOutDate:    trxDate,
            TrxOutSuppIdf: req.TrxOutSuppIdf,
            TrxOutNotes:   req.TrxOutNotes,
        }
        if err := tx.Create(&header).Error; err != nil {
            return err
        }

        for _, d := range req.Details {
            det := TrxOutDetail{
                TrxOutIDF:         header.TrxOutPK,
                TrxOutDProductIdf: d.ProductID,
                TrxOutDQtyDus:     d.QtyDus,
                TrxOutDQtyPcs:     d.QtyPcs,
            }
            if err := tx.Create(&det).Error; err != nil {
                return err
            }
        }

        return nil
    })

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"message": "trx out created"})
}

func listTrxOut(c *gin.Context) {
    var headers []TrxOutHeader
    if err := db.Preload("Details").Order("TrxOutDate desc").Find(&headers).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, headers)
}

func getTrxOut(c *gin.Context) {
    var h TrxOutHeader
    if err := db.Preload("Details").First(&h, "TrxOutPK = ?", c.Param("id")).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "transaction not found"})
        return
    }
    c.JSON(http.StatusOK, h)
}

func deleteTrxOut(c *gin.Context) {
    if err := db.Delete(&TrxOutHeader{}, "TrxOutPK = ?", c.Param("id")).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.Status(http.StatusNoContent)
}

// ======================= HANDLER: LAPORAN STOK =======================

func getStockReport(c *gin.Context) {
    whsParam := c.Query("warehouse_id") // optional
    prodParam := c.Query("product_id")  // optional

    query := `
        SELECT
            w.WhsName AS warehouse,
            p.ProductName AS product,
            SUM(m.qty_dus) AS qty_dus,
            SUM(m.qty_pcs) AS qty_pcs
        FROM (
            SELECT
                h.WhsIdf AS whs_idf,
                d.TrxInDProductIdf AS product_id,
                d.TrxInDQtyDus AS qty_dus,
                d.TrxInDQtyPcs AS qty_pcs
            FROM trx_in_details d
            JOIN trx_in_headers h ON d.TrxInIDF = h.TrxInPK
            UNION ALL
            SELECT
                h.WhsIdf AS whs_idf,
                d.TrxOutDProductIdf AS product_id,
                -d.TrxOutDQtyDus AS qty_dus,
                -d.TrxOutDQtyPcs AS qty_pcs
            FROM trx_out_details d
            JOIN trx_out_headers h ON d.TrxOutIDF = h.TrxOutPK
        ) m
        JOIN master_warehouses w ON w.WhsPK = m.whs_idf
        JOIN master_products p ON p.ProductPK = m.product_id
        WHERE 1=1
    `

    var args []interface{}
    if whsParam != "" {
        query += " AND m.whs_idf = ?"
        args = append(args, whsParam)
    }
    if prodParam != "" {
        query += " AND m.product_id = ?"
        args = append(args, prodParam)
    }

    query += " GROUP BY w.WhsName, p.ProductName ORDER BY w.WhsName, p.ProductName"

    var rows []StockRow
    if err := db.Raw(query, args...).Scan(&rows).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, rows)
}

// ======================= MAIN =======================

func main() {
    initDB()

    r := gin.Default()

    // CORS supaya bisa diakses dari React (Vite 5173)
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"*"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
    }))

    api := r.Group("/api/v1")
    {
        masters := api.Group("/masters")
        {
            masters.GET("/suppliers", getSuppliers)
            masters.POST("/suppliers", createSupplier)
            masters.GET("/suppliers/:id", getSupplier)
            masters.PUT("/suppliers/:id", updateSupplier)
            masters.DELETE("/suppliers/:id", deleteSupplier)

            masters.GET("/customers", getCustomers)
            masters.POST("/customers", createCustomer)

            masters.GET("/products", getProducts)
            masters.POST("/products", createProduct)

            masters.GET("/warehouses", getWarehouses)
            masters.POST("/warehouses", createWarehouse)
        }

        trx := api.Group("/transactions")
        {
            // Penerimaan Barang
            trx.POST("/in", createTrxIn)
            trx.GET("/in", listTrxIn)
            trx.GET("/in/:id", getTrxIn)
            trx.DELETE("/in/:id", deleteTrxIn)

            // Pengeluaran Barang
            trx.POST("/out", createTrxOut)
            trx.GET("/out", listTrxOut)
            trx.GET("/out/:id", getTrxOut)
            trx.DELETE("/out/:id", deleteTrxOut)
        }

        reports := api.Group("/reports")
        {
            reports.GET("/stock", getStockReport)
        }
    }

    if err := r.Run(":8080"); err != nil {
        log.Fatal(err)
    }
}
