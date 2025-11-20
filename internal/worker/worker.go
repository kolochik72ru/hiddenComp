package worker

import (
	"log"
	"net/http"
	"sync"
	"time"

	"hiddencomp/internal/models"
	"hiddencomp/internal/pdf"
)

// ServiceWrapper адаптер для сервисного слоя
type ServiceWrapper struct {
	GetTaskFunc  func(int64) (*models.Task, bool)
	SaveTaskFunc func(*models.Task)
	AppendFunc   func(*models.Task) error
}

// Worker — очередь задач + обработка
type Worker struct {
	service  *ServiceWrapper
	queue    chan int64
	stopChan chan struct{}
	stopped  bool
	mu       sync.Mutex
	activeWg sync.WaitGroup
}

// New создаёт воркер
func New(s interface{}) *Worker {
	sv := &ServiceWrapper{}
	return &Worker{
		service:  sv,
		queue:    make(chan int64, 1000),
		stopChan: make(chan struct{}),
	}
}

// Bind связывает сервис с воркером
func (w *Worker) Bind(get func(int64) (*models.Task, bool), save func(*models.Task), append func(*models.Task) error) {
	w.service.GetTaskFunc = get
	w.service.SaveTaskFunc = save
	w.service.AppendFunc = append
}

// Start запускает обработку очереди
func (w *Worker) Start() {
	w.mu.Lock()
	if !w.stopped && w.stopChan == nil {
		w.stopChan = make(chan struct{})
	}
	if !w.stopped {
		w.mu.Unlock()
		return
	}
	w.stopped = false
	w.stopChan = make(chan struct{})
	w.mu.Unlock()

	go w.loop()
}

// Stop останавливает воркер и ждёт завершения активных задач
func (w *Worker) Stop() {
	w.mu.Lock()
	if w.stopped {
		w.mu.Unlock()
		return
	}
	w.stopped = true
	close(w.stopChan)
	w.mu.Unlock()

	w.activeWg.Wait()
}

// Enqueue ставит задачу в очередь
func (w *Worker) Enqueue(id int64) {
	w.queue <- id
}

func (w *Worker) loop() {
	log.Println("Worker started")
	for {
		select {
		case id := <-w.queue:
			w.process(id)
		case <-w.stopChan:
			log.Println("Worker stopped")
			return
		}
	}
}

func (w *Worker) process(id int64) {
	w.activeWg.Add(1)
	defer w.activeWg.Done()

	task, ok := w.service.GetTaskFunc(id)
	if !ok {
		return
	}

	task.Status = models.StatusProcessing
	task.UpdatedAt = time.Now().UTC()
	w.service.SaveTaskFunc(task)
	w.service.AppendFunc(task)

	var wg sync.WaitGroup
	for _, link := range task.Links {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			status := checkLink(url)
			task.Results[url] = status
		}(link)
	}
	wg.Wait()

	task.Status = models.StatusDone
	task.UpdatedAt = time.Now().UTC()
	w.service.SaveTaskFunc(task)
	w.service.AppendFunc(task)
}

// ProcessSync выполняет обработку задачи синхронно
func (w *Worker) ProcessSync(id int64) {
	w.activeWg.Add(1)
	defer w.activeWg.Done()
	w.process(id)
}

func checkLink(url string) string {
	if !hasHTTP(url) {
		url = "http://" + url
	}

	client := http.Client{
		Timeout: 3 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return "unavailable"
	}
	resp.Body.Close()
	return "available"
}

func hasHTTP(u string) bool {
	return len(u) > 4 && (u[:7] == "http://" || u[:8] == "https://")
}

// GeneratePDF вызывает модуль pdf для формирования отчета
func GeneratePDF(tasks []*models.Task) ([]byte, error) {
	return pdf.Generate(tasks)
}
