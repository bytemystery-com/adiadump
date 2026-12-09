// Copyright (c) 2026 Reiner Pröls
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// SPDX-License-Identifier: MIT
//
// Author: Reiner Pröls

// AdiaDump

package adia

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
	"time"

	"go.bug.st/serial"
)

const (
	ADIA_DEF_BAUD_RATE      int    = 4800
	ADIA_MEASSURE_DATA_SIZE int    = 22
	ADIA_MEASURE_START_SEQ  string = "1210"
)

type MeasureData struct {
	DateTime    time.Time
	GlucoseMg   int
	Temperature float32
}

func (m *MeasureData) GetMmoll() float32 {
	return float32(float64(m.GlucoseMg) / 18.0182)
}

func (m *MeasureData) Print() {
	log.Printf("Date: %v", m.DateTime)
	log.Printf("  GLMg: %d mg/dl", m.GlucoseMg)
	log.Printf("  Temp: %.1f °C", m.Temperature)
}

type progress struct {
	current int
	total   int
	old     int
	notify  chan<- int
}

func (p *progress) Write(b []byte) (int, error) {
	p.current += len(b)
	pct := int(float64(p.current) / float64(p.total) * 100)
	if pct != p.old {
		p.SendNotify(pct)
		// log.Printf("\r%d%%)", pct)
		p.old = pct
	}
	return len(b), nil
}

func (p *progress) SendNotify(val int) {
	if p.notify != nil {
		select {
		case p.notify <- val:
		default:
		}
	}
}

type timeoutPortWrapper struct {
	io.Reader
}

func (w timeoutPortWrapper) Read(p []byte) (int, error) {
	n, err := w.Reader.Read(p)
	if n == 0 && err == nil {
		return 0, fmt.Errorf("serial read timeout")
	}
	return n, err
}

func GetData(portName string, notify chan<- int) ([]*MeasureData, error) {
	mode := &serial.Mode{
		BaudRate: ADIA_DEF_BAUD_RATE,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
		InitialStatusBits: &serial.ModemOutputBits{
			DTR: false,
			RTS: false,
		},
	}

	port, err := serial.Open(portName, mode)
	if err != nil {
		return nil, err
	}
	time.Sleep(100 * time.Millisecond)

	_ = port.ResetInputBuffer()

	port.SetReadTimeout(2000 * time.Millisecond)

	_, err = port.Write([]byte("S\r"))
	if err != nil {
		return nil, err
	}
	reader := bufio.NewReader(timeoutPortWrapper{port})
	header, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	header = strings.TrimRight(header, "\r\n")
	var number int
	fmt.Sscanf(header, "S%d", &number)

	data := make([]byte, number*ADIA_MEASSURE_DATA_SIZE)
	prog := &progress{total: len(data), notify: notify}
	_, err = io.ReadFull(io.TeeReader(reader, prog), data)
	if err != nil {
		return nil, err
	}

	result := make([]*MeasureData, 0, number)

	for i := 0; i < number; i++ {
		record := string(data[i*ADIA_MEASSURE_DATA_SIZE : (i+1)*ADIA_MEASSURE_DATA_SIZE])
		// log.Printf("%d - %s", i, string(record))
		// log.Printf("%d - %x | %s", i, []byte(record), record)
		d, err := parseLine(record)
		if err == nil {
			result = append(result, d)
			// d.Print()
		} else {
			log.Printf("%v", err)
		}
	}
	return result, nil
}

func verifyChecksum(line string) bool {
	if len(line) < ADIA_MEASSURE_DATA_SIZE {
		return false
	}
	var sum int
	for i := 0; i < 20; i++ {
		sum += int(line[i])
	}
	c0 := byte(sum % 64)
	if c0 < 20 {
		c0 += 64
	}
	c1 := c0 * 2
	return line[20] == c0 && line[21] == c1
}

func parseLine(line string) (*MeasureData, error) {
	if !strings.HasPrefix(line, ADIA_MEASURE_START_SEQ) || len(line) < ADIA_MEASSURE_DATA_SIZE {
		return nil, fmt.Errorf("invalid format")
	}

	if !verifyChecksum(line) {
		return nil, fmt.Errorf("invalid checksum")
	}

	ts, err := time.ParseInLocation("0601021504", line[4:14], time.Local)
	if err != nil {
		return nil, fmt.Errorf("invalid time stamp (%w)", err)
	}

	bzMg, err := strconv.Atoi(line[14:17])
	if err != nil {
		return nil, err
	}

	temp, err := strconv.Atoi(line[17:20])
	if err != nil {
		return nil, err
	}

	return &MeasureData{
		DateTime:    ts,
		GlucoseMg:   bzMg,
		Temperature: float32(float64(temp) / 10.0),
	}, nil
}
