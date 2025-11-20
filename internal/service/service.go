package service

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"sync/atomic"

	"hiddencomp/internal/models"
	"hiddencomp/internal/storage"
	"hiddencomp/internal/worker"
)

type Service struct {
	store  *storage.Storage
	worker *worker.Worker
	mu     sync.RWMutex
	tasks  map[int64]*models.Task
	nextID int64
}

func New() *Service {
	st := storage.NewStorage("tasks.jsonl")
	s := &Service{
		store: st,
		tasks: make(map[int64]*models.Task),
	}

	// загрузка задач
	_ = st.LoadAll(func(t *models.Task) error {
		if t.ID > s.nextID {
			s.nextID = t.ID
		}
		s.tasks[t.ID] = t
		return nil
	})

	w := worker.New(nil)
	w.Bind(s.GetTask, s.SaveTask, s.store.Append)
	s.worker = w

	return s
}

func (s *Service) StartWorker() {
	s.worker.Start()
}

func (s *Service) Shutdown() {
	s.worker.Stop()
}

func (s *Service) newTask(links []string) *models.Task {
	id := atomic.AddInt64(&s.nextID, 1)
	return models.NewTask(id, links)
}

func (s *Service) HandleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	var req struct {
		Links []string `json:"links"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	t := s.newTask(req.Links)
	s.mu.Lock()
	s.tasks[t.ID] = t
	s.mu.Unlock()

	s.store.Append(t)

	// Синхронная обработка
	s.worker.ProcessSync(t.ID)

	resp := map[string]interface{}{
		"links":     t.Results,
		"links_num": t.ID,
	}

	out, _ := json.Marshal(resp)
	w.Header().Set("Content-Type", "application/json")
	w.Write(out)
}

func (s *Service) HandleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		IDs []int64 `json:"links_list"`
	}

	body, _ := io.ReadAll(r.Body)
	json.Unmarshal(body, &req)

	tasks := make([]*models.Task, 0, len(req.IDs))
	s.mu.RLock()
	for _, id := range req.IDs {
		if t, ok := s.tasks[id]; ok {
			tasks = append(tasks, t)
		}
	}
	s.mu.RUnlock()

	pdfBytes, err := worker.GeneratePDF(tasks)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")
	w.Write(pdfBytes)
}

// Admin endpoints
func (s *Service) HandleAdminStop(w http.ResponseWriter, r *http.Request) {
	s.worker.Stop()
	w.Write([]byte("worker stopped"))
}

func (s *Service) HandleAdminStart(w http.ResponseWriter, r *http.Request) {
	s.worker.Start()
	w.Write([]byte("worker started"))
}

func (s *Service) HandleCleanup(w http.ResponseWriter, r *http.Request) {
	s.store.Cleanup()
	w.Write([]byte("storage cleaned"))
}

// вспомогательные методы для воркера
func (s *Service) GetTask(id int64) (*models.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	return t, ok
}

func (s *Service) SaveTask(t *models.Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[t.ID] = t
}
