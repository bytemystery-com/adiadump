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

package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"adiadump/adia"

	"github.com/cloudfoundry/jibber_jabber"
	"go.bug.st/serial/enumerator"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

func main() {
	ports, _ := enumerator.GetDetailedPortsList()
	for index, item := range ports {
		s := item.Name
		if item.IsUSB {
			s += " (USB)"
		}
		fmt.Printf("%d.  %s\n", index+1, s)
	}
	/*
		ports, _ := serial.GetPortsList()
		for index, item := range ports {
			log.Printf("%d. Port: %v", index+1, item)
		}
	*/
	fmt.Printf("Please select an option for the device (0=cancel) and press [ENTER]: ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}

	input := strings.TrimSpace(scanner.Text())
	if input == "" {
		input = "1"
	}

	index, err := strconv.Atoi(input)
	if index == 0 {
		return
	}
	if err != nil || index < 1 || index > len(ports) {
		fmt.Printf("Invalid input.\n")
		return
	}

	port := ports[index-1].Name
	fmt.Printf("Please plug in the device and press [ENTER]")
	bufio.NewScanner(os.Stdin).Scan()
	notify := make(chan int, 10)
	go func() {
		for item := range notify {
			fmt.Printf("%d %%\r", item)
		}
	}()
	data, err := adia.GetData(port, notify)
	if err != nil {
		fmt.Printf("Error during read in (%v).\n", err)
		return
	}
	if len(data) == 0 {
		fmt.Printf("No data stored\n")
		return
	}
	fmt.Printf("Give csv file name (leave empty for auto) and press [ENTER]: ")
	if !scanner.Scan() {
		return
	}
	input = strings.TrimSpace(scanner.Text())
	if input == "" {
		input = fmt.Sprintf("%s_%s", data[0].DateTime.Format("20060201"), data[len(data)-1].DateTime.Format("20060201"))
	}
	ext := filepath.Ext(input)
	if ext == "" {
		input += ".csv"
	}
	fullPath, err := filepath.Abs(input)
	if err != nil {
		fmt.Printf("Error during Abs (%v).\n", err)
		return
	}
	f, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		fmt.Printf("Error during open file '%s' (%v).\n", fullPath, err)
		return
	}
	defer f.Close()
	locale, err := jibber_jabber.DetectIETF()
	if err != nil {
		locale = "en-US"
	}
	p := message.NewPrinter(language.Make(locale))
	f.WriteString("DateTime;Blood Glucose [mg/dl];Blood Glucose [mmol/l];Temperature [°C]\r\n")
	for _, item := range data {
		p.Fprintf(f, "%s;%d;%.1f;%.1f\r\n", item.DateTime.Format("02.01.2006 15:04"), item.GlucoseMg, item.GetMmoll(), item.Temperature)
	}
	fmt.Printf("Export in file '%s' with %d entries was done.\n", fullPath, len(data))
}
