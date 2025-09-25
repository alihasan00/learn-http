package request

import (
	"errors"
	"io"
	"regexp"
	"strings"
)

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type Request struct {
	RequestLine RequestLine
}

func parseRequestLine(content string) string {
	return strings.Split(content, "\r\n")[0]
}

func alphanumericCheck(str string) bool {
	var IsLetter = regexp.MustCompile(`^[a-zA-Z]+$`).MatchString
	return IsLetter(str)
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	content, err := io.ReadAll(reader)
	if err != nil {
		return &Request{}, err
	}

	contentStr := string(content)
	requestLineStr := parseRequestLine(contentStr)
	requestLineParts := strings.Split(requestLineStr, " ")

	if len(requestLineParts) < 3 {
		return &Request{}, errors.New("invalid parts")
	}

	method := requestLineParts[0]
	httpVersion := requestLineParts[len(requestLineParts)-1]
	target := requestLineParts[len(requestLineParts)-2]
	httpVersion = strings.Split(httpVersion, "/")[1]

	if !alphanumericCheck(method) {
		return &Request{}, errors.New("invalid request method")
	}

	if httpVersion != "1.1" {
		return &Request{}, errors.New("invalid http version")
	}

	RequestLine := RequestLine{
		HttpVersion:   httpVersion,
		RequestTarget: target,
		Method:        method,
	}
	return &Request{RequestLine}, nil
}
