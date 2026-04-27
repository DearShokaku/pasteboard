package main

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/atotto/clipboard"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.design/x/hotkey"
)

type ClipboardItem struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	Timestamp int64  `json:"timestamp"`
}

type App struct {
	ctx           context.Context
	storage       *Storage
	clipboardChan chan string
	isMonitoring  bool
	hotkeys       []*hotkey.Hotkey
	hotkeyStop    chan struct{}
	mu            sync.Mutex
}

func NewApp() *App {
	storage, err := NewStorage()
	if err != nil {
		log.Fatal("Failed to initialize storage:", err)
	}

	return &App{
		storage:       storage,
		clipboardChan: make(chan string, 10),
		hotkeys:       []*hotkey.Hotkey{},
		hotkeyStop:    make(chan struct{}),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.StartMonitoring()
	a.RegisterHotkeys()
}

func (a *App) Shutdown() {
	a.StopMonitoring()
	a.UnregisterHotkeys()
}

func (a *App) StartMonitoring() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.isMonitoring {
		return
	}

	a.isMonitoring = true
	go a.monitorClipboard()
	go a.processClipboardItems()
	log.Println("Clipboard monitoring started")
}

func (a *App) StopMonitoring() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.isMonitoring {
		return
	}

	a.isMonitoring = false
	log.Println("Clipboard monitoring stopped")
}

func (a *App) monitorClipboard() {
	var lastContent string
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		a.mu.Lock()
		if !a.isMonitoring {
			a.mu.Unlock()
			return
		}
		a.mu.Unlock()

		select {
		case <-ticker.C:
			content, err := clipboard.ReadAll()
			if err != nil {
				continue
			}

			if content != lastContent && strings.TrimSpace(content) != "" {
				lastContent = content
				a.clipboardChan <- content
			}
		}
	}
}

func (a *App) processClipboardItems() {
	for content := range a.clipboardChan {
		a.mu.Lock()
		isMonitoring := a.isMonitoring
		a.mu.Unlock()

		if !isMonitoring {
			return
		}

		item := &ClipboardItem{
			ID:        generateID(),
			Content:   content,
			Timestamp: time.Now().Unix(),
		}

		err := a.storage.AddItem(item)
		if err != nil {
			log.Println("Failed to add item:", err)
			continue
		}

		runtime.EventsEmit(a.ctx, "clipboard:new", item)
	}
}

func (a *App) GetHistory() []*ClipboardItem {
	return a.storage.GetAllItems()
}

func (a *App) SearchHistory(query string) []*ClipboardItem {
	if strings.TrimSpace(query) == "" {
		return a.storage.GetAllItems()
	}

	query = strings.ToLower(query)
	var results []*ClipboardItem

	for _, item := range a.storage.GetAllItems() {
		if strings.Contains(strings.ToLower(item.Content), query) {
			results = append(results, item)
		}
	}

	return results
}

func (a *App) CopyToClipboard(id string) error {
	item := a.storage.GetItemByID(id)
	if item == nil {
		return nil
	}

	return clipboard.WriteAll(item.Content)
}

func (a *App) DeleteItem(id string) error {
	return a.storage.DeleteItem(id)
}

func (a *App) ClearHistory() error {
	return a.storage.ClearAll()
}

func (a *App) RegisterHotkeys() {
	go func() {
		a.mu.Lock()
		if len(a.hotkeys) > 0 {
			a.mu.Unlock()
			log.Println("Hotkeys already registered")
			return
		}
		a.mu.Unlock()

		hk, err := hotkey.Register(hotkey.Ctrl+hotkey.Alt, 'V')
		if err != nil {
			log.Printf("Failed to register hotkey: %v", err)
			return
		}

		a.mu.Lock()
		a.hotkeys = append(a.hotkeys, hk)
		a.hotkeyStop = make(chan struct{})
		stopChan := a.hotkeyStop
		a.mu.Unlock()

		log.Println("Hotkeys registered: Ctrl+Alt+V")

		for {
			select {
			case <-stopChan:
				return
			case <-hk.Keydown():
				log.Println("Hotkey pressed: Ctrl+Alt+V")
				a.ShowWindow()
			}
		}
	}()
}

func (a *App) UnregisterHotkeys() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if len(a.hotkeys) == 0 {
		return
	}

	select {
	case a.hotkeyStop <- struct{}{}:
	default:
	}

	for _, hk := range a.hotkeys {
		err := hk.Unregister()
		if err != nil {
			log.Printf("Failed to unregister hotkey: %v", err)
		}
	}

	a.hotkeys = []*hotkey.Hotkey{}
	log.Println("Hotkeys unregistered")
}

func (a *App) ShowWindow() {
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowFocus(a.ctx)
}

func (a *App) HideWindow() {
	runtime.WindowHide(a.ctx)
}

func (a *App) MinimizeWindow() {
	runtime.WindowMinimise(a.ctx)
}

func (a *App) CloseWindow() {
	runtime.Quit(a.ctx)
}

func (a *App) WindowSetPosition(x, y int) {
	runtime.WindowSetPosition(a.ctx, x, y)
}

func (a *App) WindowGetPosition() (int, int) {
	return runtime.WindowGetPosition(a.ctx)
}

func (a *App) WindowSetSize(width, height int) {
	runtime.WindowSetSize(a.ctx, width, height)
}

func (a *App) WindowGetSize() (int, int) {
	return runtime.WindowGetSize(a.ctx)
}

func (a *App) ToggleWindow() {
	if runtime.WindowIsVisible(a.ctx) {
		runtime.WindowHide(a.ctx)
	} else {
		runtime.WindowShow(a.ctx)
		runtime.WindowFocus(a.ctx)
	}
}
