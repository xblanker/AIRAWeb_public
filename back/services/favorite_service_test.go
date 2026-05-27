package services

import (
	"fmt"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"warehouse-web/models"
)

func newFavoriteTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := fmt.Sprintf("file:favorites-%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.TestPaper{}, &models.Problem{}, &models.Favorite{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func seedFavoriteFixture(t *testing.T, db *gorm.DB) {
	t.Helper()

	paper := models.TestPaper{ID: 1, CourseID: "CS1018F", Name: "FDS", CreatedAt: time.Now().UTC()}
	if err := db.Create(&paper).Error; err != nil {
		t.Fatalf("create paper: %v", err)
	}
	problem := models.Problem{ID: 1, TestpaperID: paper.ID, SourceID: "a", Order: 1, Test: "p1", Answer: "A"}
	if err := db.Create(&problem).Error; err != nil {
		t.Fatalf("create problem: %v", err)
	}
}

func TestAddFavoriteIsIdempotent(t *testing.T) {
	db := newFavoriteTestDB(t)
	seedFavoriteFixture(t, db)
	service := NewFavoriteService(db, NewPaperService(db))

	if err := service.AddFavorite(7, 1); err != nil {
		t.Fatalf("add favorite: %v", err)
	}
	if err := service.AddFavorite(7, 1); err != nil {
		t.Fatalf("add duplicate favorite: %v", err)
	}

	var count int64
	if err := db.Model(&models.Favorite{}).Count(&count).Error; err != nil {
		t.Fatalf("count favorites: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected one favorite, got %d", count)
	}
}
