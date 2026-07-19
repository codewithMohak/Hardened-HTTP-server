package http

import (
	"bufio"
	"strings"
)

func Parse(raw string) Request {

	req := Request{
		Headers: make(map[string]string),
	}

	reader := bufio.NewReader(strings.NewReader(raw))

	line, _ := reader.ReadString('\n')

	line = strings.TrimSpace(line)

	parts := strings.Split(line, " ")

	if len(parts) >= 3 {

		req.Method = parts[0]

		req.Path = parts[1]

		req.Version = parts[2]
	}

	for {

		line, err := reader.ReadString('\n')

		if err != nil {
			break
		}

		line = strings.TrimSpace(line)

		if line == "" {
			break
		}

		header := strings.SplitN(line, ":", 2)

		if len(header) != 2 {
			continue
		}

		req.Headers[strings.TrimSpace(header[0])] =
			strings.TrimSpace(header[1])
	}

	return req
}
