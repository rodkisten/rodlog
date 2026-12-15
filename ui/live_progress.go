package ui

import (
	"image/color"
	"math"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type LiveTick time.Time

type LiveTask struct {
	Title string
	Percent float64
	Known bool
	Started time.Time
	Finished bool
	Failed bool
}

type LiveProgress struct {
	Task LiveTask
	Spinner spinner.Model
	Progress progress.Model
	Width int
	FPS int
	Phase float64
	Enabled bool
}

func NewLiveProgress(width int) LiveProgress {
	s := spinner.New()
	s.Spinner = spinner.Dot
	p := progress.New(progress.WithDefaultGradient(), progress.WithWidth(max(8, width-12)))
	return LiveProgress{Spinner:s, Progress:p, Width:width, FPS:12, Enabled:true}
}

func (m LiveProgress) Tick() tea.Cmd {
	return tea.Tick(time.Second/time.Duration(max(1,min(m.FPS,30))),func(t time.Time) tea.Msg { return LiveTick(t) })
}

func (m LiveProgress) Init() tea.Cmd {
	return tea.Batch(m.Spinner.Tick,m.Tick())
}

func (m LiveProgress) Update(msg tea.Msg) (LiveProgress,tea.Cmd) {
	if m.Task.Finished || !m.Enabled { return m,nil }
	switch msg := msg.(type) {
	case LiveTick:
		m.Phase = math.Mod(m.Phase+0.22,2*math.Pi)
		return m,m.Tick()
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.Spinner,cmd=m.Spinner.Update(msg)
		return m,cmd
	case progress.FrameMsg:
		model,cmd:=m.Progress.Update(msg)
		m.Progress=model
		return m,cmd
	}
	return m,nil
}

func (m *LiveProgress) Start(title string) {
	m.Task=LiveTask{Title:title,Started:time.Now()}
	m.Phase=0
}

func (m *LiveProgress) SetPercent(value float64) tea.Cmd {
	if math.IsNaN(value) { return nil }
	m.Task.Known=true
	m.Task.Percent=max(0,min(value,1))
	return m.Progress.SetPercent(m.Task.Percent)
}

func (m *LiveProgress) Finish(failed bool) {
	m.Task.Finished=true
	m.Task.Failed=failed
}

func (m LiveProgress) pulseColor() color.Color {
	factor:=0.65+0.35*(1+math.Sin(m.Phase))/2
	return color.RGBA{R:uint8(187*factor),G:uint8(154*factor),B:uint8(247*factor),A:255}
}

func (m LiveProgress) View() string {
	if m.Task.Title=="" { return "" }
	elapsed:=time.Since(m.Task.Started).Round(time.Millisecond)
	duration:=lipgloss.NewStyle().Foreground(lipgloss.Color("#bb9af7")).Italic(true).Render("◷ "+elapsed.String())
	if m.Task.Finished {
		role:=Success
		if m.Task.Failed { role=Error }
		return Glyph(role,false)+" "+m.Task.Title+" · "+duration
	}
	title:=lipgloss.NewStyle().Foreground(m.pulseColor()).Bold(true).Render(m.Spinner.View()+" "+m.Task.Title)
	bar:=m.indeterminate()
	if m.Task.Known { bar=m.Progress.View() }
	return strings.Join([]string{title,bar,duration},"\n")
}

func (m LiveProgress) indeterminate() string {
	width:=max(8,m.Width-4)
	position:=int((1+math.Sin(m.Phase))*float64(width-5)/2)
	var out strings.Builder
	for i:=0;i<width;i++ {
		if i>=position && i<position+5 {
			out.WriteString(lipgloss.NewStyle().Foreground(m.pulseColor()).Render("━"))
		} else {
			out.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#354052")).Render("─"))
		}
	}
	return "  "+out.String()
}
