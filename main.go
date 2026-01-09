package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

type Subject struct {
	ID    int
	Name  string
	Grade int
	Notes string
}

var subjects []Subject
var nextID = 1

func main() {
	addStartData()

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/add", addHandler)
	http.HandleFunc("/view", viewHandler)
	http.HandleFunc("/stats", statsHandler)

	fmt.Println("🚀 Сервер запущено на http://localhost:8080")
	fmt.Println("📍 Доступні маршрути:")
	fmt.Println("   • GET / (список предметів)")
	fmt.Println("   • GET /stats (статистика)")
	fmt.Println("   • POST /add (додавання предмету)")
	fmt.Println("   • GET /view?id=1 (перегляд предмету)")
	fmt.Println("⏹️  Для зупинки натисніть Ctrl+C")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if r.Method != http.MethodGet {
		http.Error(w, "❌ Метод не дозволений", http.StatusMethodNotAllowed)
		return
	}

	fmt.Fprintln(w, "=== МОЯ КАРТОТЕКА ПРЕДМЕТІВ ===\n")

	fmt.Fprintf(w, "Предмети (%d):\n", len(subjects))
	for _, s := range subjects {
		fmt.Fprintf(w, "%d. %s - Оцінка: %d/12\n", s.ID, s.Name, s.Grade)
	}
	fmt.Fprintf(w, "\nВсьго предметів: %d\n", len(subjects))
}

func viewHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "❌ Метод не дозволений", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "❌ ПОМИЛКА: ID параметр обов'язковий", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "❌ Некоректний ID", http.StatusBadRequest)
		return
	}

	for _, s := range subjects {
		if s.ID == id {
			fmt.Fprintln(w, "=== ПЕРЕГЛЯД ПРЕДМЕТУ ===\n")
			fmt.Fprintf(w, "ID: %d\n", s.ID)
			fmt.Fprintf(w, "Назва: %s\n", s.Name)
			fmt.Fprintf(w, "Оцінка: %d/12\n", s.Grade)
			fmt.Fprintf(w, "Нотатки: %s\n", s.Notes)
			return
		}
	}
	http.Error(w, fmt.Sprintf("❌ ПОМИЛКА: Предмет з ID=%d не знайдено", id), http.StatusNotFound)
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "❌ Метод не дозволений", http.StatusMethodNotAllowed)
		return
	}

	if len(subjects) == 0 {
		fmt.Fprintln(w, "📊 Даних поки немає")
		return
	}
	sum := 0
	best := subjects[0]
	worst := subjects[0]

	for _, s := range subjects {
		sum += s.Grade
		if s.Grade > best.Grade {
			best = s
		}
		if s.Grade < worst.Grade {
			worst = s
		}
	}

	averange := float64(sum) / float64(len(subjects))

	fmt.Fprintln(w, "=== СТАТИСТИКА НАВЧАННЯ ===\n")
	fmt.Fprintf(w, "Всього предметів: %d\n", len(subjects))
	fmt.Fprintf(w, "Середній бал: %.1f/12\n", averange)
	fmt.Fprintf(w, "Найкраща оцінка: %d/12 (%s)\n", best.Grade, best.Name)
	fmt.Fprintf(w, "Найгірша оцінка: %d/12 (%s)\n", worst.Grade, worst.Name)
}

func addHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if r.Method != http.MethodPost {
		http.Error(w, "❌ Метод не дозволений", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "❌ Помилка обробки форми", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	gradeStr := r.FormValue("grade")
	notes := r.FormValue("notes")

	if name == "" || gradeStr == "" {
		http.Error(w, "❌ Назва та оцінка обов'язкові", http.StatusBadRequest)
		return
	}

	grade, err := strconv.Atoi(gradeStr)
	if err != nil {
		http.Error(w, "❌ Оцінка повинна бути числом", http.StatusBadRequest)
		return
	}

	subject := Subject{
		ID:    nextID,
		Name:  name,
		Grade: grade,
		Notes: notes,
	}

	subjects = append(subjects, subject)
	nextID++

	fmt.Fprintln(w, "✅ ПРЕДМЕТ ДОДАНО УСПІШНО!\n")
	fmt.Fprintf(w, "ID: %d\n", subject.ID)
	fmt.Fprintf(w, "Назва: %s\n", subject.Name)
	fmt.Fprintf(w, "Оцінка: %d/12\n", subject.Grade)
	fmt.Fprintf(w, "Нотатки: %s\n", subject.Notes)
}

func addStartData() {
	subjects = append(subjects, Subject{
		ID:    nextID,
		Name:  "Математика",
		Grade: 10,
		Notes: "Складний предмет, потрібно більше практики з інтегралами",
	})
	nextID++

	subjects = append(subjects, Subject{
		ID:    nextID,
		Name:  "Фізика",
		Grade: 8,
		Notes: "Важко з формулами",
	})
	nextID++

	subjects = append(subjects, Subject{
		ID:    nextID,
		Name:  "Програмування",
		Grade: 12,
		Notes: "Найулюбленіший предмет",
	})
	nextID++
}
