package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/user"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/server/app"
	"github.com/bitbyone/uniflow/internal/server/core/plans"
)

// The configuration as plans, at a terminal: uniflow as it is, a plan
// checked, and a plan applied once the person says so (ADR 0020).

// planFlags are a plan command's: where the control plane is, and the
// plan, a file or - for standard input.
func planFlags(name string, args []string) (server, spec string, yes bool) {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	dir := fs.String("config", app.DefaultConfigDir(), "configuration directory, to find the control plane")
	srv := fs.String("server", "", "the control plane's address, rather than the configuration's")
	file := fs.String("spec", "", "the plan: a file, or - for standard input")
	y := fs.Bool("yes", false, "apply without asking")
	_ = fs.Parse(args)
	server = *srv
	if server == "" {
		server = app.ServerURL(*dir)
	}
	return strings.TrimRight(server, "/"), *file, *y
}

func state(args []string) {
	server, _, _ := planFlags("state", args)
	var out json.RawMessage
	must(call(server, "GET", "/api/state", nil, &out))
	var pretty bytes.Buffer
	_ = json.Indent(&pretty, out, "", "  ")
	fmt.Println(pretty.String())
}

func validate(args []string) {
	server, file, _ := planFlags("validate", args)
	spec := readSpec(file)
	var c plans.Check
	must(call(server, "POST", "/api/plans/check", spec, &c))
	printCheck(c)
	if len(c.Concerns) > 0 {
		os.Exit(1)
	}
}

func apply(args []string) {
	server, file, yes := planFlags("apply", args)
	spec := readSpec(file)
	var c plans.Check
	must(call(server, "POST", "/api/plans/check", spec, &c))
	printCheck(c)
	if len(c.Concerns) > 0 {
		os.Exit(1)
	}
	if !yes && !confirm("Apply it?") {
		fmt.Println("Nothing changed.")
		return
	}
	who := "cli"
	if u, err := user.Current(); err == nil {
		who = u.Username
	}
	var proposed struct {
		Plan plans.Plan `json:"plan"`
	}
	must(call(server, "POST", "/api/plans", map[string]any{"spec": json.RawMessage(spec), "by": who}, &proposed))
	var p plans.Plan
	must(call(server, "POST", fmt.Sprintf("/api/plans/%d/apply", proposed.Plan.ID), map[string]string{"by": who}, &p))
	fmt.Printf("Plan %d %s.\n", p.ID, p.State)
	for _, r := range p.Results {
		line := fmt.Sprintf("%d. %s %s %s", r.Step, r.Action, r.Kind, r.Name)
		if r.Error != "" {
			line += ": " + r.Error
		}
		fmt.Println(line)
	}
	if p.State != plans.StateApplied {
		os.Exit(1)
	}
}

func readSpec(file string) []byte {
	var data []byte
	var err error
	switch file {
	case "":
		fmt.Fprintln(os.Stderr, "--spec FILE, or --spec - for standard input")
		os.Exit(2)
	case "-":
		data, err = io.ReadAll(os.Stdin)
	default:
		data, err = os.ReadFile(file)
	}
	must(err)
	return data
}

func printCheck(c plans.Check) {
	counts := map[string]int{}
	for _, ch := range c.Changes {
		counts[ch.Action]++
		fmt.Printf("%d. %s %s %s\n", ch.Step, ch.Action, ch.Kind, ch.Name)
		for _, f := range ch.Fields {
			if f.From != "" {
				fmt.Printf("     %s: %s → %s\n", f.Name, f.From, f.To)
			} else {
				fmt.Printf("     %s: %s\n", f.Name, f.To)
			}
		}
	}
	fmt.Printf("%d to add · %d to change · %d to do · %d as they are\n",
		counts[plans.ActionAdd], counts[plans.ActionChange], counts[plans.ActionDo], counts[plans.ActionNone])
	for _, concern := range c.Concerns {
		fmt.Println("concern:", concern)
	}
}

func confirm(question string) bool {
	fmt.Print(question + " [y/N] ")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.EqualFold(strings.TrimSpace(line), "y") || strings.EqualFold(strings.TrimSpace(line), "yes")
}

// call asks the control plane, and reads its answer into out.
func call(server, method, path string, body, out any) error {
	var in io.Reader
	switch b := body.(type) {
	case nil:
	case []byte:
		in = bytes.NewReader(b)
	default:
		data, err := json.Marshal(b)
		if err != nil {
			return err
		}
		in = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, server+path, in)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 2 * time.Minute}).Do(req)
	if err != nil {
		return fmt.Errorf("the control plane at %s: %w", server, err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		var e struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(data, &e) == nil && e.Error != "" {
			return fmt.Errorf("%s", e.Error)
		}
		return fmt.Errorf("%s %s: %s", method, path, res.Status)
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, out)
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "uniflow:", err)
		os.Exit(1)
	}
}
