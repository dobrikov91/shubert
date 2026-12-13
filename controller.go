package main

import (
	"dobrikov91/shubert/model"
	"fmt"
	"log"
)

type Controller struct {
	EditMode    bool
	Config      *model.Config
	midiDevices *model.MidiDevices
	web         *WebServer
	onChange    Coalescer // runs OnChange (fader/knob) commands, latest value wins

	Port    string
	Version string
}

func NewController(path string, port string, version string) (*Controller, error) {
	c, err := model.NewConfig(path)
	if err != nil {
		return nil, err
	}

	d := model.NewMidiDevices()
	return &Controller{
		EditMode:    false,
		Config:      c,
		midiDevices: d,
		web:         nil, // add later
		Port:        port,
		Version:     version,
	}, nil
}

func (c *Controller) MainLoop(debug bool) {
	if !debug {
		// trick to remove error logs
		go c.midiDevices.ScanInputDevices()
	} else {
		fmt.Println("DEBUG MODE")
	}

	for {
		e := <-c.midiDevices.Event
		fmt.Println(e)

		if c.EditMode {
			err := c.handleEdit(e)
			if err != nil && debug {
				log.Print(err)
			}
		} else {
			c.dispatch(e)
		}
	}
}

func (c *Controller) handleEdit(e model.Event) error {
	if id, err := c.Config.GetEventId(e); err == nil {
		if c.web != nil {
			c.web.broadcast <- model.Commands{HighlightId: id + 1, Commands: []model.Command{}}
		}
		return fmt.Errorf("event already present")
	}

	e.Value = 0
	c.Config.AddCommand(model.Command{
		Event:     e,
		Alias:     "",
		Trigger:   "OnPress",
		Command:   "",
		TimeoutMs: 0,
	})

	if c.web != nil {
		c.web.broadcast <- c.Config.Data
		c.web.broadcast <- model.Commands{HighlightId: len(c.Config.Data.Commands), Commands: []model.Command{}}
	}

	return nil
}

// findCommand returns the command for the event (with its value filled in)
// and highlights it in the web UI.
func (c *Controller) findCommand(e model.Event) (model.Command, error) {
	cmd, id, err := c.Config.GetCommandWithId(e)
	if err != nil {
		return model.Command{}, fmt.Errorf("command not found %v", err)
	}
	cmd.Event.Value = e.Value

	// +1 is un ugly trick to avoid omitting field in json
	if c.web != nil {
		c.web.broadcast <- model.Commands{HighlightId: id + 1, Commands: []model.Command{}}
	}

	return cmd, nil
}

// handleCommand runs the command for the event and waits for its result.
func (c *Controller) handleCommand(e model.Event) (string, error) {
	cmd, err := c.findCommand(e)
	if err != nil {
		return "", err
	}
	return model.RunCommand(cmd)
}

// dispatch runs the command for an incoming event.
//
// OnChange commands (faders, knobs) go through the coalescer: they don't block
// the event loop, and while one runs only the newest value is kept. A fast
// fader move therefore applies the final position right away instead of
// replaying every intermediate step. Press/release commands run in order, as
// before.
func (c *Controller) dispatch(e model.Event) {
	cmd, err := c.findCommand(e)
	if err != nil {
		log.Print(err)
		return
	}

	if cmd.Trigger == "OnChange" {
		c.onChange.Submit(eventKey(cmd.Event), func() {
			logResult(model.RunCommand(cmd))
		})
		return
	}

	logResult(model.RunCommand(cmd))
}

// eventKey identifies a control independently of its current value.
func eventKey(e model.Event) string {
	return fmt.Sprintf("%s/%d/%d", e.Device, e.Channel, e.Key)
}

func logResult(output string, err error) {
	if err != nil {
		log.Print(err)
	} else {
		log.Print(output)
	}
}
