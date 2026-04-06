package test

import (
	"os"
	"taskflow/internal/functional"
	"testing"
)

func TestInitDB(t *testing.T) {
	testDBPath := "./test_taskflow.db"
	defer os.Remove(testDBPath)

	db, err := functional.InitDB(testDBPath)
	if err != nil {
		t.Fatalf("Ожидалось успешное создание БД, но получена ошибка: %v", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		t.Errorf("База данных создана, но недоступна (Ping failed): %v", err)
	}
}

func TestCreateTask(t *testing.T) {
	testDBPath := "./test_taskflow.db"
	defer os.Remove(testDBPath)

	db, _ := functional.InitDB(testDBPath)
	defer db.Close()

	id, err := functional.CreateTask(db, "Тестовая задача", "Описание для теста", "2026-12-31", "Высокий")
	if err != nil {
		t.Errorf("Ошибка при выполнении CreateTask: %v", err)
	}
	if id <= 0 {
		t.Errorf("Ожидался ID задачи больше 0, но получено: %d", id)
	}
}
