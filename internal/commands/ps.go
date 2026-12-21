package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/containerd/console"
	"github.com/drycc/controller-sdk-go/api"
	"github.com/drycc/controller-sdk-go/events"
	"github.com/drycc/controller-sdk-go/ps"
	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/i18n"
	"github.com/drycc/workflow-cli/pkg/logging"
	"golang.org/x/net/websocket"
)

const (
	stdinChannel  = "\x00"
	stdoutChannel = "\x01"
	stderrChannel = "\x02"
	errorChannel  = "\x03"
	resizeChannel = "\x04"
)

// PsList lists an app's processes.
func (d *DryccCmd) PsList(appID string, results int) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	if results == defaultLimit {
		results = s.Limit
	}

	processes, _, err := ps.List(s.Client, appID, results)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	printProcesses(d, appID, processes)

	return nil
}

// PsLogs returns the logs from a pod.
func (d *DryccCmd) PsLogs(appID, podID string, lines int, follow bool, container string, previous bool) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	request := api.PodLogsRequest{
		Lines:     lines,
		Follow:    follow,
		Container: container,
		Previous:  previous,
	}
	conn, err := ps.Logs(s.Client, appID, podID, request)
	if err != nil {
		return err
	}
	defer conn.Close()
	for {
		var message string
		err := websocket.Message.Receive(conn, &message)
		if err != nil {
			if err != io.EOF {
				log.Printf("error: %v", err)
			}
			break
		}
		logging.PrintLog(os.Stdout, strings.TrimRight(string(message), "\n"))
	}
	return nil
}

// PsExec executes a command in a pod.
func (d *DryccCmd) PsExec(appID, podID string, tty, stdin bool, command []string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	request := api.Command{
		Tty:     tty,
		Stdin:   stdin,
		Command: command,
	}
	conn, err := ps.Exec(s.Client, appID, podID, request)
	if err != nil {
		return err
	}
	defer conn.Close()
	if stdin {
		streamExec(conn, tty)
	} else {
		printExec(d, conn)
	}
	return nil
}

// PsDescribe describe an app's processes.
func (d *DryccCmd) PsDescribe(appID, podID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	// The 1000 is fake for now until API understands limits
	podState, _, err := ps.Describe(s.Client, appID, podID, 1000)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	table := d.getDefaultFormatTable([]string{})
	for _, containerState := range podState {
		table.Append([]string{i18n.T("Container:"), containerState.Container})
		table.Append([]string{i18n.T("Image:"), containerState.Image})
		table.Append([]string{i18n.T("Command:")})
		for _, command := range containerState.Command {
			table.Append([]string{"", fmt.Sprintf("- %v", command)})
		}
		table.Append([]string{i18n.T("Args:")})
		for _, arg := range containerState.Args {
			table.Append([]string{"", fmt.Sprintf("- %v", arg)})
		}
		// Status/Reason/Message
		if containerState.Status != "" {
			table.Append([]string{i18n.T("Status:"), containerState.Status})
		}
		if containerState.Reason != "" {
			table.Append([]string{i18n.T("Reason:"), containerState.Reason})
		}
		if containerState.Message != "" {
			table.Append([]string{i18n.T("Message:"), containerState.Message})
		}
		// State
		for key := range containerState.State {
			table.Append([]string{i18n.T("State:"), key})
			value := containerState.State[key]
			for innerKey := range value {
				innerValue := strconv.Quote(fmt.Sprintf("%v", value[innerKey]))
				if innerKey == "started_at" || innerKey == "finished_at" {
					if value[innerKey] != nil {
						innerValue = d.formatTime(fmt.Sprintf("%s", value[innerKey]))
					} else {
						innerValue = i18n.T("<none>")
					}
				}
				table.Append([]string{d.indentString(innerKey, 2), strings.Trim(innerValue, `"`)})
			}
		}
		// LastState
		for key := range containerState.LastState {
			table.Append([]string{i18n.T("Last State:"), key})
			value := containerState.LastState[key]
			for innerKey := range value {
				innerValue := strconv.Quote(fmt.Sprintf("%v", value[innerKey]))
				if innerKey == "started_at" || innerKey == "finished_at" {
					if value[innerKey] != nil {
						innerValue = d.formatTime(fmt.Sprintf("%s", value[innerKey]))
					} else {
						innerValue = i18n.T("<none>")
					}
				}
				table.Append([]string{d.indentString(innerKey, 2), strings.Trim(innerValue, `"`)})
			}
		}
		table.Append([]string{i18n.T("Ready:"), fmt.Sprintf("%v", containerState.Ready)})
		table.Append([]string{i18n.T("Restart Count:"), fmt.Sprintf("%v", containerState.RestartCount)})
		table.Append([]string{})
	}
	table.Render()
	// display events
	events, _, err := events.ListPodEvents(s.Client, appID, podID, 1000)
	if err != nil {
		return err
	}
	if len(events) != 0 {
		// table event
		te := d.getDefaultFormatTable([]string{})
		te.Append([]string{i18n.T("Events:")})
		te.Append([]string{d.indentString(i18n.T("REASON"), 2), i18n.T("MESSAGE"), i18n.T("CREATED")})
		for _, ev := range events {
			te.Append([]string{
				d.indentString(ev.Reason, 2),
				ev.Message,
				d.formatTime(ev.Created),
			})
		}
		te.Render()
	}
	return nil
}

// PsDelete delete an pod.
func (d *DryccCmd) PsDelete(appID string, podIDs []string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	pods := strings.Join(podIDs, ",")
	d.Printf(i18n.T("Deleting %s from %s... "), pods, appID)

	quit := progress(d.WOut)
	err = ps.Delete(s.Client, appID, pods)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

func printProcesses(d *DryccCmd, appID string, input []api.Pods) {
	processes := ps.ByType(input)

	if len(processes) == 0 {
		d.Println(fmt.Sprintf(i18n.T("No processes found in %s app."), appID))
	} else {
		table := d.getDefaultFormatTable([]string{i18n.T("NAME"), i18n.T("RELEASE"), i18n.T("STATE"), i18n.T("PTYPE"), i18n.T("READY"), i18n.T("RESTARTS"), i18n.T("STARTED")})
		for _, process := range processes {
			for _, pod := range process.PodsList {
				table.Append([]string{
					pod.Name,
					pod.Release,
					pod.State,
					pod.Type,
					pod.Ready,
					fmt.Sprintf("%v", pod.Restarts),
					d.formatTime(pod.Started),
				})
			}
		}
		table.Render()
	}
}

func printExec(d *DryccCmd, conn *websocket.Conn) error {
	var data string
	err := websocket.Message.Receive(conn, &data)
	if err != nil {
		if err != io.EOF {
			log.Printf("error: %v", err)
		}
		return nil
	}
	message, err := parseChannelMessage(data)
	if err == nil {
		d.Printf("%s", message)
	}
	return err
}

func runRecvTask(conn *websocket.Conn, c console.Console, recvChan, sendChan chan string) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		for {
			var data string
			err := websocket.Message.Receive(conn, &data)
			if err != nil {
				cancel()
				break
			}
			message, err := parseChannelMessage(data)
			if err != nil {
				cancel()
				break
			}
			recvChan <- message
		}
	}()
	go func() {
		buf := make([]byte, 1024)
		for {
			size, err := c.Read(buf)
			if err == io.EOF {
				cancel()
				break
			} else if err != nil {
				continue
			}
			sendChan <- string(buf[:size])
		}
	}()
	return ctx, cancel
}

func runResizeTask(conn *websocket.Conn, c console.Console) {
	go func() {
		var size console.WinSize
		for {
			if tmpSize, err := c.Size(); err == nil {
				if size.Height != tmpSize.Height || size.Width != tmpSize.Width {
					size = tmpSize
					message := fmt.Sprintf(`{"Height": %d, "Width": %d}`, size.Height, size.Width)
					if err := websocket.Message.Send(conn, resizeChannel+message); err != nil {
						break
					}
				}
			}
			time.Sleep(time.Duration(1) * time.Second)
		}
	}()
}

func streamExec(conn *websocket.Conn, tty bool) error {
	c := console.Current()
	defer c.Reset()
	if tty {
		if err := c.SetRaw(); err != nil {
			return err
		}
		runResizeTask(conn, c)
	}
	recvChan, sendChan := make(chan string, 10), make(chan string, 10)
	ctx, cancel := runRecvTask(conn, c, recvChan, sendChan)
	defer cancel()
	defer close(recvChan)
	defer close(sendChan)
	for {
		select {
		case <-ctx.Done():
			return nil
		case message := <-sendChan:
			if err := websocket.Message.Send(conn, stdinChannel+message); err != nil {
				return err
			}
		case message := <-recvChan:
			c.Write([]byte(message))
		}
	}
}

func parsePsTargets(targets []string) (map[string]int, error) {
	targetMap := make(map[string]int)
	regex := regexp.MustCompile(`^([a-z0-9]+(?:-[a-z0-9]+)*)=([0-9]+)$`)
	var err error

	for _, target := range targets {
		if regex.MatchString(target) {
			captures := regex.FindStringSubmatch(target)
			targetMap[captures[1]], err = strconv.Atoi(captures[2])
			if err != nil {
				return nil, err
			}
		} else {
			return nil, fmt.Errorf(i18n.T("'%s' does not match the pattern 'ptype=num', ex: web=2"), target)
		}
	}

	return targetMap, nil
}

func parseChannelMessage(data string) (string, error) {
	channel, message := data[0], data[1:]
	if string(channel) == errorChannel {
		data := make(map[string]any)
		// the error channel carries a JSON-encoded metav1.Status
		json.Unmarshal([]byte(message), &data)
		if value, hasKey := data["message"]; hasKey {
			if message, ok := value.(string); ok {
				return message, nil
			}
			return "", fmt.Errorf(i18n.T("message is not string, type: %T"), message)
		}
		return "", nil
	}
	return message, nil
}
