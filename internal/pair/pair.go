package pair

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"sync"
	"time"
)

type PairManager struct {
	mu            sync.Mutex
	codeToDesktop map[string]string
	desktopToCode map[string]string
	expires       map[string]time.Time
	codeLen       int
	expireSecs    int
}

func NewPairManager(codeLen, expireSecs int) *PairManager {
	return &PairManager{
		codeToDesktop: make(map[string]string),
		desktopToCode: make(map[string]string),
		expires:       make(map[string]time.Time),
		codeLen:       codeLen,
		expireSecs:    expireSecs,
	}
}

func (pm *PairManager) GenerateCode(desktopID string) string {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if code, ok := pm.desktopToCode[desktopID]; ok {
		delete(pm.codeToDesktop, code)
		delete(pm.desktopToCode, desktopID)
		delete(pm.expires, code)
	}
	code := randomDigits(pm.codeLen)
	pm.codeToDesktop[code] = desktopID
	pm.desktopToCode[desktopID] = code
	pm.expires[code] = time.Now().Add(time.Duration(pm.expireSecs) * time.Second)
	return code
}

func (pm *PairManager) ValidateCode(phoneID, code string) (desktopID string, ok bool) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	desktopID, exists := pm.codeToDesktop[code]
	if !exists {
		return "", false
	}
	if time.Now().After(pm.expires[code]) {
		delete(pm.codeToDesktop, code)
		delete(pm.desktopToCode, desktopID)
		delete(pm.expires, code)
		return "", false
	}
	// 每次验证成功刷新过期时间
	pm.expires[code] = time.Now().Add(time.Duration(pm.expireSecs) * time.Second)
	return desktopID, true
}

func (pm *PairManager) RemoveCode(desktopID string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	code, ok := pm.desktopToCode[desktopID]
	if !ok {
		return
	}
	delete(pm.codeToDesktop, code)
	delete(pm.desktopToCode, desktopID)
	delete(pm.expires, code)
}

func randomDigits(n int) string {
	result := make([]byte, n)
	for i := 0; i < n; i++ {
		num, _ := rand.Int(rand.Reader, big.NewInt(10))
		result[i] = byte('0') + byte(num.Int64())
	}
	return string(result)
}

func FormatCode(code string) string {
	if len(code) == 6 {
		return fmt.Sprintf("%s %s", code[:3], code[3:])
	}
	if len(code) == 4 {
		return fmt.Sprintf("%s %s", code[:2], code[2:])
	}
	return code
}
