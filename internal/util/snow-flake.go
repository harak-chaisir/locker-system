package util

import (
	"fmt"
	"sync"
	"time"
)

type CodeGenerator struct {
	nodeID        uint16
	sequence      uint16
	lastTimestamp int64
	mutex         sync.Mutex
}

func NewCodeGenerator(nodeID uint16) *CodeGenerator {
	return &CodeGenerator{
		nodeID: nodeID % 1024, // Ensure nodeID is within 10 bits
	}
}

func (g *CodeGenerator) Generate() string {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	timestamp := time.Now().UnixMilli()

	//Reset sequence if timestamp changed
	if timestamp != g.lastTimestamp {
		g.sequence = 0
		g.lastTimestamp = timestamp
	} else {
		g.sequence++
		if g.sequence > 4096 {
			//Wait for next millisecond if sequence exceeds 12 bits
			for timestamp <= g.lastTimestamp {
				time.Sleep(time.Microsecond * 100)
				timestamp = time.Now().UnixMilli()
			}
			g.sequence = 0
			g.lastTimestamp = timestamp
		}
	}
	timePart := (timestamp % 100)  //00-99(2 digits)
	nodePart := (g.nodeID % 10)    //0-9(1 digit)
	seqPart := (g.sequence % 1000) //000-999(3 digits)

	code := timePart*10000 + int64(nodePart)*1000 + int64(seqPart)
	return fmt.Sprintf("%06d", code)
}
