package main

import (
	"fmt"
	"net/url"
	"os"
	"reflect"
	"testing"
)

func Test_splitStringHalfBySpace(t *testing.T) {
	data := []struct {
		in             string
		outOne, outTwo string
	}{
		{
			"/cmd args",
			"/cmd", "args",
		}, {
			"/cmd   args",
			"/cmd", "args",
		}, {
			"/cmd",
			"/cmd", "",
		}, {
			"plain text",
			"plain", "text",
		}, {
			"plain     text",
			"plain", "text",
		}, {
			"",
			"", "",
		},
	}

	for _, item := range data {
		one, two := splitStringHalfBySpace(item.in)
		if !(one == item.outOne && two == item.outTwo) {
			t.Errorf("Failing for \"%s\"\nexpected: (%#v, %#v)\nreal: (%#v, %#v)\n", item.in, item.outOne, item.outTwo, one, two)
		}
	}
}

func Test_cleanUserName(t *testing.T) {
	data := []struct {
		in  string
		out string
	}{
		{
			"1234",
			"1234",
		}, {
			"name",
			"name",
		}, {
			"@name",
			"name",
		}, {
			" name@str ",
			" namestr ",
		}, {
			"",
			"",
		},
	}

	for _, item := range data {
		out := cleanUserName(item.in)
		if out != item.out {
			t.Errorf("Failing for \"%s\"\nexpected: %s, real: %s\n", item.in, item.out, out)
		}
	}
}

func Test_parseBotCommand(t *testing.T) {
	data := []struct {
		// in
		pathRaw, shellCmd string
		// out
		path    string
		command Command
		errFunc error
	}{
		{
			pathRaw:  "/cmd",
			shellCmd: "ls",
			// out
			path: "/cmd",
			command: Command{
				shellCmd:    "ls",
				description: "",
				vars:        nil,
				isMarkdown:  false,
			},
			errFunc: nil,
		},
		{
			pathRaw:  "/",
			shellCmd: "ls",
			// out
			path: "/",
			command: Command{
				shellCmd:    "ls",
				description: "",
				vars:        nil,
				isMarkdown:  false,
			},
			errFunc: nil,
		},
		// empty shell command
		{
			pathRaw:  "/cmd",
			shellCmd: "",
			// out
			path: "",
			command: Command{
				shellCmd:    "",
				description: "",
				vars:        nil,
				isMarkdown:  false,
			},
			errFunc: fmt.Errorf("error"),
		},
		{
			pathRaw:  "/cmd:vars=VAR1,VAR2:desc=Command name",
			shellCmd: "ls",
			// out
			path: "/cmd",
			command: Command{
				shellCmd:    "ls",
				description: "Command name",
				vars:        []string{"VAR1", "VAR2"},
				isMarkdown:  false,
			},
			errFunc: nil,
		},
		{
			// markdown test
			pathRaw:  "/cmd:vars=VAR1,VAR2:desc=Command name:md",
			shellCmd: "ls",
			// out
			path: "/cmd",
			command: Command{
				shellCmd:    "ls",
				description: "Command name",
				vars:        []string{"VAR1", "VAR2"},
				isMarkdown:  true,
			},
			errFunc: nil,
		},
		{
			pathRaw:  "/:plain_text",
			shellCmd: "ls",
			// out
			path: "/:plain_text",
			command: Command{
				shellCmd:    "ls",
				description: "",
				vars:        nil,
				isMarkdown:  false,
			},
			errFunc: nil,
		},
		{
			pathRaw:  "/:image",
			shellCmd: "ls",
			// out
			path: "",
			command: Command{
				shellCmd:    "",
				description: "",
				vars:        nil,
				isMarkdown:  false,
			},
			errFunc: fmt.Errorf("/:image not implemented"),
		},
		{
			pathRaw:  "/:plain_text:desc=Name",
			shellCmd: "ls",
			// out
			path: "/:plain_text",
			command: Command{
				shellCmd:    "ls",
				description: "Name",
				vars:        nil,
				isMarkdown:  false,
			},
			errFunc: nil,
		},
		{
			pathRaw:  "/cmd:ttl=300:md",
			shellCmd: "ls",
			// out
			path: "/cmd",
			command: Command{
				shellCmd:   "ls",
				isMarkdown: true,
				ttl:        300,
			},
			errFunc: nil,
		},
		{
			pathRaw:  "/:plain_text:ttl=60",
			shellCmd: "ls",
			// out
			path: "/:plain_text",
			command: Command{
				shellCmd: "ls",
				ttl:      60,
			},
			errFunc: nil,
		},
		{
			pathRaw:  "/cmd:ttl=0",
			shellCmd: "ls",
			// out
			path:    "",
			command: Command{},
			errFunc: fmt.Errorf("error"),
		},
		{
			pathRaw:  "/cmd:ttl=abc",
			shellCmd: "ls",
			// out
			path:    "",
			command: Command{},
			errFunc: fmt.Errorf("error"),
		},
		{
			pathRaw:  "/cmd:ttl=172801",
			shellCmd: "ls",
			// out
			path:    "",
			command: Command{},
			errFunc: fmt.Errorf("error"),
		},
		{
			pathRaw:  "/cmd:cron=3600:md",
			shellCmd: "ls",
			// out
			path: "/cmd",
			command: Command{
				shellCmd:   "ls",
				isMarkdown: true,
				cron:       3600,
			},
			errFunc: nil,
		},
		{
			pathRaw:  "/cmd:cron=0",
			shellCmd: "ls",
			// out
			path:    "",
			command: Command{},
			errFunc: fmt.Errorf("error"),
		},
		{
			pathRaw:  "/cmd:cron=abc",
			shellCmd: "ls",
			// out
			path:    "",
			command: Command{},
			errFunc: fmt.Errorf("error"),
		},
		{
			pathRaw:  "/:plain_text:cron=60",
			shellCmd: "ls",
			// out
			path:    "",
			command: Command{},
			errFunc: fmt.Errorf("error"),
		},
		{
			pathRaw:  "/cmd:ttl=10m:cron=2h",
			shellCmd: "ls",
			// out
			path: "/cmd",
			command: Command{
				shellCmd: "ls",
				ttl:      600,
				cron:     7200,
			},
			errFunc: nil,
		},
		{
			pathRaw:  "/cmd:ttl=2d",
			shellCmd: "ls",
			// out
			path: "/cmd",
			command: Command{
				shellCmd: "ls",
				ttl:      172800,
			},
			errFunc: nil,
		},
		{
			pathRaw:  "/cmd:ttl=49h",
			shellCmd: "ls",
			// out
			path:    "",
			command: Command{},
			errFunc: fmt.Errorf("error"),
		},
		{
			pathRaw:  "/cmd:cron=1d",
			shellCmd: "ls",
			// out
			path: "/cmd",
			command: Command{
				shellCmd: "ls",
				cron:     86400,
			},
			errFunc: nil,
		},
		{
			pathRaw:  "/cmd:cron=5x",
			shellCmd: "ls",
			// out
			path:    "",
			command: Command{},
			errFunc: fmt.Errorf("error"),
		},
	}

	for _, item := range data {
		path, command, errFunc := parseBotCommand(item.pathRaw, item.shellCmd)
		commandMust := fmt.Sprintf("%#v", item.command)
		commandGet := fmt.Sprintf("%#v", command)

		if path != item.path || ((errFunc == nil) != (item.errFunc == nil) || commandGet != commandMust) {
			t.Errorf("Failing for %v (path: %s)\nMust: %s\nGot:  %#v\n", item, path, commandMust, command)
		}
	}

	invalidPaths := []string{
		"",
		" ",
		"NotValidPath",
		" /cmd",
		"/:aaa",
		"/cmd:aaa=23",
		"/cmd:aaa",
		"/cmd:desc",
		"/cmd:desc=",
		"/cmd:vars=,,,,",
	}
	for _, path := range invalidPaths {
		_, _, errFunc := parseBotCommand(path, "ls")
		if errFunc == nil {
			t.Errorf("Failing check invalid path for: %s", path)
		}
	}
}

func Test_stringIsEmpty(t *testing.T) {
	data := []struct {
		in  string
		out bool
	}{
		{
			"1234",
			false,
		}, {
			" str ",
			false,
		}, {
			"",
			true,
		}, {
			"  ",
			true,
		}, {
			"\n",
			true,
		}, {
			"  \ndew",
			false,
		},
	}

	for _, item := range data {
		out := stringIsEmpty(item.in)
		if out != item.out {
			t.Errorf("Failing for %#v\nexpected: %v, real: %v\n", item.in, item.out, out)
		}
	}
}

func Test_splitStringLinesBySize(t *testing.T) {
	data := []struct {
		in      string
		maxSize int
		out     []string
	}{
		{
			"12345",
			6,
			[]string{"12345"},
		}, {
			"12345\n67890",
			11,
			[]string{"12345\n67890"},
		}, {
			"1234567890\n1234567890",
			3,
			[]string{"1234567890", "1234567890"},
		}, {
			"12\n34\n56\n78\n90",
			6,
			[]string{"12\n34", "56\n78", "90"},
		}, {
			"12\n34aaaaaaaaaaaaa\n56\n78\n90",
			6,
			[]string{"12", "34aaaaaaaaaaaaa", "56\n78", "90"},
		},
	}

	for _, item := range data {
		out := splitStringLinesBySize(item.in, item.maxSize)
		mustOut := fmt.Sprintf("%#v", item.out)
		getOut := fmt.Sprintf("%#v", out)
		if mustOut != getOut {
			t.Errorf("Failing for %#v (by %d)\nexpected: %s, real: %s\n", item.in, item.maxSize, mustOut, getOut)
		}
	}
}

func Test_getRandomCode(t *testing.T) {
	rnd := getRandomCode()
	if len(rnd) == 0 {
		t.Errorf("getRandomCode() failed")
	}
}

func Test_getOsUserHomeDir(t *testing.T) {
	userDir := getOsUserHomeDir()
	if len(userDir) == 0 {
		t.Errorf("1. getOsUserHomeDir() failed")
	}
	_, err := os.Stat(userDir)
	if err != nil {
		t.Errorf("2. getOsUserHomeDir() failed")
	}
}

func Test_errChain(t *testing.T) {
	err := errChain()
	if err != nil {
		t.Errorf("1. errChain() empty failed")
	}

	err = errChain(func() error { return nil })
	if err != nil {
		t.Errorf("2. errChain() failed")
	}

	err = errChain(func() error { return nil }, func() error { return nil })
	if err != nil {
		t.Errorf("3. errChain() failed")
	}

	err = errChain(func() error { return fmt.Errorf("error") })
	if err == nil {
		t.Errorf("4. errChain() failed")
	}

	err = errChain(func() error { return nil }, func() error { return fmt.Errorf("error") })
	if err == nil {
		t.Errorf("5. errChain() failed")
	}

	var1 := false
	err = errChain(func() error { return fmt.Errorf("error") }, func() error { var1 = true; return nil })
	if err == nil || var1 {
		t.Errorf("6. errChain() failed")
	}
}

func Test_getShellAndParams(t *testing.T) {
	shell, params, err := getShellAndParams("ls", "sh", false)
	if shell != "sh" || !reflect.DeepEqual(params, []string{"-c", "ls"}) || err != nil {
		t.Errorf("1. getShellAndParams() failed")
	}

	shell, params, err = getShellAndParams("ls", "bash", false)
	if shell != "bash" || !reflect.DeepEqual(params, []string{"-c", "ls"}) || err != nil {
		t.Errorf("3. getShellAndParams() failed")
	}

	shell, params, err = getShellAndParams("ls -l -a", "", false)
	if shell != "ls" || !reflect.DeepEqual(params, []string{"-l", "-a"}) || err != nil {
		t.Errorf("4. getShellAndParams() failed")
	}

	shell, params, err = getShellAndParams("ls -l 'a b'", "", false)
	if shell != "ls" || !reflect.DeepEqual(params, []string{"-l", "a b"}) || err != nil {
		t.Errorf("5. getShellAndParams() failed")
	}

	_, _, err = getShellAndParams("ls '-l", "", false)
	if err == nil {
		t.Errorf("6. getShellAndParams() failed")
	}
}

func Test_parseDurationSeconds(t *testing.T) {
	data := []struct {
		in    string
		out   int
		isErr bool
	}{
		{"60", 60, false},
		{"60s", 60, false},
		{"100m", 6000, false},
		{"100h", 360000, false},
		{"10d", 864000, false},
		{"1d", 86400, false},
		{"", 0, true},
		{"s", 0, true},
		{"m", 0, true},
		{"0", 0, true},
		{"0m", 0, true},
		{"-5", 0, true},
		{"+5", 0, true},
		{"5 m", 0, true},
		{"5M", 0, true},
		{"5w", 0, true},
		{"1.5h", 0, true},
		{"abc", 0, true},
		{"10mm", 0, true},
		{"99999999999999999999d", 0, true},
		{"30000d", 0, true},
	}

	for _, item := range data {
		out, err := parseDurationSeconds(item.in)
		if (err != nil) != item.isErr || out != item.out {
			t.Errorf("Failing for %q: expected %d (err: %v), got %d (err: %v)", item.in, item.out, item.isErr, out, err)
		}
	}
}

func Test_flagURL(t *testing.T) {
	data := []struct {
		in  string
		err string
	}{
		{"http://example.com", ""},
		{"https://bot.example.com/path/to/bot", ""},
		{"https://", "missing host or scheme in 'https://'"},
		{"localhost", "missing host or scheme in 'localhost'"},
	}

	u := urlValue{&url.URL{}}
	for _, item := range data {
		var errStr string
		err := u.Set(item.in)
		if err != nil {
			errStr = err.Error()
		}

		if errStr != item.err {
			t.Errorf("Failing for \"%s\"\nexpected: (%#v)\nreal: (%#v)\n", item.in, item.err, err)
		}
	}
}
