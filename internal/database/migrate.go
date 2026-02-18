package database

import (
    "log"
    "github.com/padapook/central-monitor/internal/model"
    "gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
    log.Println("เข้า migrate")

    if err := db.AutoMigrate(
        &model.ServiceStatus{},
    ); err != nil {
        return err
    }

	if err := seedDefaultServices(db); err != nil {
        log.Printf("Seeding failed: %v", err)
    }

    if err := createIndexes(db); err != nil {
        return err
    }

    log.Println("auto migrate successfully")
    return nil
}

func createIndexes(db *gorm.DB) error {
    return db.Exec("CREATE INDEX IF NOT EXISTS idx_services_url ON service_statuses (url)").Error
}

func seedDefaultServices(db *gorm.DB) error {
    defaultService := model.ServiceStatus{
        Name: "Self Monitor",
        URL:  "http://localhost:3000/health",
        Status: true,
    }
    return db.Where(model.ServiceStatus{URL: defaultService.URL}).FirstOrCreate(&defaultService).Error
}