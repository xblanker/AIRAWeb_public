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

func newWrongBookTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := fmt.Sprintf("file:wrongbook-%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.WrongQuestion{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func seedWrongQuestion(t *testing.T, db *gorm.DB) {
	t.Helper()

	wrong := models.WrongQuestion{
		UserID:      7,
		ProblemID:   3,
		CourseID:    "CS1018F",
		PaperID:     1,
		Status:      models.WrongStatusUnmastered,
		WrongCount:  1,
		LastWrongAt: time.Now().UTC(),
	}
	if err := db.Create(&wrong).Error; err != nil {
		t.Fatalf("create wrong question: %v", err)
	}
}

func TestUpdateWrongQuestionRejectsInvalidStatus(t *testing.T) {
	db := newWrongBookTestDB(t)
	seedWrongQuestion(t, db)
	service := NewWrongBookService(db, NewPaperService(db))

	status := "invalid_repro_status"
	if _, err := service.UpdateWrongQuestion(7, 3, nil, &status); err == nil {
		t.Fatalf("expected invalid status to be rejected")
	}

	var wrong models.WrongQuestion
	if err := db.Where("user_id = ? AND problem_id = ?", 7, 3).First(&wrong).Error; err != nil {
		t.Fatalf("load wrong question: %v", err)
	}
	if wrong.Status != models.WrongStatusUnmastered {
		t.Fatalf("expected status to remain %q, got %q", models.WrongStatusUnmastered, wrong.Status)
	}
}

func TestUpdateWrongQuestionAllowsValidStatus(t *testing.T) {
	db := newWrongBookTestDB(t)
	seedWrongQuestion(t, db)
	service := NewWrongBookService(db, NewPaperService(db))

	status := models.WrongStatusMastered
	updated, err := service.UpdateWrongQuestion(7, 3, nil, &status)
	if err != nil {
		t.Fatalf("update valid status: %v", err)
	}
	if updated.Status != models.WrongStatusMastered {
		t.Fatalf("expected status %q, got %q", models.WrongStatusMastered, updated.Status)
	}
}
