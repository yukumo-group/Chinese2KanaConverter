package polyphonic

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"sync"

	"github.com/yukumo-group/Chinese2KanaConverter/internal/cpyconverter"
)

// Manager manages polyphonic phrases
type Manager struct {
	sync.RWMutex
	Heteronym      map[string]string `json:"heteronym"`
	targetFilePath string
	dictPath       string
}

// NewManager creates new manager
func NewManager() *Manager {
	return &Manager{
		Heteronym:      make(map[string]string),
		targetFilePath: "polyphonic.json",
		dictPath:       "dict.txt",
	}
}

// NewManagerFromFile creates new manager through reading .json file
func NewManagerFromFile(
	targetFilePath string,
	targetDictPath string,
) (*Manager, error) {
	var newManager *Manager
	_, err := os.Stat(targetFilePath)
	if err == nil {
		data, err := os.ReadFile(targetFilePath)
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(data, &newManager)
		if err != nil {
			return nil, err
		}
	} else {
		if os.IsNotExist(err) {
			newManager = NewManager()
			jsonData, err := json.Marshal(
				newManager,
			)
			if err != nil {
				return nil, err
			}
			err = os.WriteFile(
				targetFilePath,
				jsonData,
				0644,
			)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	_, err = os.Stat(targetDictPath)
	if err != nil {
		if os.IsNotExist(err) {
			err = WriteDict(
				newManager.GetData(),
				targetDictPath,
			)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	err = cpyconverter.InitGSEDict(
		targetDictPath,
	)
	newManager.targetFilePath = targetFilePath
	newManager.dictPath = targetDictPath
	return newManager, nil
}

// SetTargetFile sets target file for storing polyphonics
func (manager *Manager) SetTargetFile(
	targetFilePath string,
	targetDictPath string,
) {
	manager.Lock()
	defer manager.Unlock()
	manager.targetFilePath = targetFilePath
	manager.dictPath = targetDictPath
}

// SaveGSEDict saves gse dict for splitting chinese
func (manager *Manager) SaveGSEDict() error {
	manager.Lock()
	defer manager.Unlock()
	err := WriteDict(
		manager.Heteronym,
		manager.dictPath,
	)
	if err != nil {
		return err
	}
	err = cpyconverter.InitGSEDict(
		manager.dictPath,
	)
	return err
}

// Save saves the file
func (manager *Manager) Save() error {
	manager.Lock()
	defer manager.Unlock()
	data, err := json.Marshal(
		manager,
	)
	if err != nil {
		return err
	}
	err = os.WriteFile(
		manager.targetFilePath,
		data,
		0644,
	)
	return err
}

// load loads the heteronyms.
// **Unlocked!**
func (manager *Manager) load() {
	cpyconverter.DumpHeteronymMap(
		maps.Clone(manager.Heteronym),
	)
}

// Initialize initializes the manager
func (manager *Manager) Initialize() {
	manager.Lock()
	defer manager.Unlock()
	manager.load()
}

// AddPolyphonic adds new polyphonic.
// e.g. "都会区" and "dū huì qū"
func (manager *Manager) AddPolyphonic(
	chinese string,
	pinyin string,
) {
	manager.Lock()
	defer manager.Unlock()
	manager.Heteronym[chinese] = pinyin
	manager.load()
}

// GetData gets polyphonic map
func (manager *Manager) GetData() map[string]string {
	manager.RLock()
	defer manager.RUnlock()
	result := maps.Clone(manager.Heteronym)
	return result
}

// DeletePolyphonic deletes one pair of polyphonic
func (manager *Manager) DeletePolyphonic(
	chinese string,
) error {
	manager.Lock()
	defer manager.Unlock()
	_, exists := manager.Heteronym[chinese]
	if !exists {
		return fmt.Errorf(
			"%s does not exxists in the list of polyphonics",
			chinese,
		)
	}
	delete(manager.Heteronym, chinese)
	return nil
}
