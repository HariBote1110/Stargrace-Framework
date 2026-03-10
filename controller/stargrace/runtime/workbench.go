package runtime

import (
	"fmt"
	"strings"
	"time"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
	"github.com/yuki/stargrace-framework/controller/stargrace/ui"
)

const (
	ActionNavigate         = "navigate"
	ActionSetNotifications = "set_notifications"
	ActionSetTheme         = "set_theme"
	ActionSetFontScale     = "set_font_scale"
	ActionSetReminderDate  = "set_reminder_date"
	ActionSetEmail         = "set_email"
	ActionStartJob         = "start_job"
	ActionFailJob          = "fail_job"
	ActionResetJob         = "reset_job"
)

const (
	AsyncStateIdle    = "idle"
	AsyncStateLoading = "loading"
	AsyncStateSuccess = "success"
	AsyncStateError   = "error"
)

type WorkbenchApp struct {
	title         string
	route         string
	notifications bool
	theme         string
	fontScale     float64
	reminderDate  string
	email         string
	emailState    string
	emailMessage  string
	jobState      string
	jobMessage    string
	lastDoc       schema.Document
}

func NewWorkbenchApp(title string) *WorkbenchApp {
	trimmedTitle := strings.TrimSpace(title)
	if trimmedTitle == "" {
		trimmedTitle = "Stargrace Workbench"
	}

	return &WorkbenchApp{
		title:         trimmedTitle,
		route:         "home",
		notifications: true,
		theme:         "system",
		fontScale:     1,
		reminderDate:  time.Now().Format("2006-01-02"),
		emailState:    "idle",
		emailMessage:  "メールアドレスを入力してください",
		jobState:      AsyncStateIdle,
		jobMessage:    "ジョブは未実行です",
	}
}

func (a *WorkbenchApp) ApplyEvent(event schema.Event) bool {
	action := strings.TrimSpace(event.Action)
	switch action {
	case ActionNavigate:
		route := strings.TrimSpace(event.Value)
		if route == "" && event.Payload != nil && event.Payload.String != nil {
			route = strings.TrimSpace(*event.Payload.String)
		}
		if route == "" {
			return false
		}
		a.route = route
		return true
	case ActionSetNotifications:
		value, ok := extractBoolValue(event)
		if !ok {
			return false
		}
		a.notifications = value
		return true
	case ActionSetTheme:
		value := strings.TrimSpace(event.Value)
		if value == "" && event.Payload != nil && event.Payload.String != nil {
			value = strings.TrimSpace(*event.Payload.String)
		}
		if value == "" {
			return false
		}
		a.theme = value
		return true
	case ActionSetFontScale:
		value, ok := extractNumberValue(event)
		if !ok {
			return false
		}
		a.fontScale = value
		return true
	case ActionSetReminderDate:
		value := strings.TrimSpace(event.Value)
		if value == "" && event.Payload != nil && event.Payload.String != nil {
			value = strings.TrimSpace(*event.Payload.String)
		}
		if value == "" {
			return false
		}
		a.reminderDate = value
		return true
	case ActionSetEmail:
		value := strings.TrimSpace(event.Value)
		if value == "" && event.Payload != nil && event.Payload.String != nil {
			value = strings.TrimSpace(*event.Payload.String)
		}
		a.email = value
		result := ValidateEmail(value)
		a.emailState = result.State
		a.emailMessage = result.Message
		return true
	case ActionStartJob:
		a.jobState = AsyncStateLoading
		a.jobMessage = "ジョブを処理中です..."
		return true
	case ActionFailJob:
		a.jobState = AsyncStateError
		a.jobMessage = "ジョブが失敗しました"
		return true
	case ActionResetJob:
		a.jobState = AsyncStateSuccess
		a.jobMessage = "ジョブが正常完了しました"
		return true
	default:
		return false
	}
}

func (a *WorkbenchApp) RenderDocument() schema.Document {
	document := a.buildDocument()
	a.lastDoc = cloneDocument(document)
	return document
}

func (a *WorkbenchApp) RenderPatchDocument() schema.PatchDocument {
	nextDocument := a.buildDocument()
	patch := BuildPatchDocument(a.lastDoc, nextDocument)
	a.lastDoc = cloneDocument(nextDocument)
	return patch
}

func (a *WorkbenchApp) buildDocument() schema.Document {
	navigation := ui.NavigationStack(a.route,
		a.buildHomeScreen(),
		a.buildSettingsScreen(),
		a.buildJobsScreen(),
	).ID("nav_root").Action(ActionNavigate)

	return ui.Document(
		ui.VStack(
			ui.Text(a.title).ID("workbench_title").Font("bold").Size(22).ColourToken("text.primary").
				AccessibilityLabel("ワークベンチタイトル"),
			navigation,
		).ID("root").Spacing(12).Padding(8),
	)
}

func (a *WorkbenchApp) buildHomeScreen() *ui.Element {
	return ui.Screen("home", "Home",
		ui.VStack(
			ui.Text("Routing Preview").Font("medium").Size(14).ColourToken("text.primary"),
			ui.Text(fmt.Sprintf("現在ルート: %s", a.route)).ColourToken("text.secondary").Size(12).
				AccessibilityLabel("現在ルート").
				AccessibilityValue(a.route),
		).Spacing(8),
	)
}

func (a *WorkbenchApp) buildSettingsScreen() *ui.Element {
	return ui.Screen("settings", "Settings",
		ui.VStack(
			ui.Toggle("通知を有効化", a.notifications).
				ID("toggle_notifications").
				Action(ActionSetNotifications).
				AccessibilityLabel("通知設定").
				AccessibilityHint("オンで通知を有効化します").
				AccessibilityValue(fmt.Sprintf("%t", a.notifications)),
			ui.Picker("Theme", a.theme, []schema.SelectOption{
				{Value: "system", Label: "System"},
				{Value: "light", Label: "Light"},
				{Value: "dark", Label: "Dark"},
			}).ID("theme_picker").Action(ActionSetTheme).AccessibilityLabel("テーマ選択"),
			ui.Slider(a.fontScale, 0.8, 1.8, 0.1).
				ID("font_scale").
				Action(ActionSetFontScale).
				AccessibilityLabel("フォントスケール").
				AccessibilityValue(fmt.Sprintf("%.1f", a.fontScale)),
			ui.DatePicker("Reminder Date", a.reminderDate).
				ID("reminder_date").
				Action(ActionSetReminderDate).
				AccessibilityLabel("リマインド日付"),
			ui.TextField(a.email).
				ID("email_input").
				Placeholder("メールアドレスを入力して Enter").
				Action(ActionSetEmail).
				AccessibilityLabel("メールアドレス入力"),
			ui.ValidationMessage(a.emailState, a.emailMessage).
				ID("email_validation").
				AccessibilityLabel("メールアドレス検証結果").
				AccessibilityValue(a.emailState),
			ui.Text(fmt.Sprintf("通知: %t / Theme: %s / Scale: %.1f", a.notifications, a.theme, a.fontScale)).
				ID("settings_summary").ColourToken("text.secondary").Size(12),
		).Spacing(10),
	)
}

func (a *WorkbenchApp) buildJobsScreen() *ui.Element {
	asyncState := ui.AsyncState(a.jobState, a.jobMessage).ID("job_state")
	switch a.jobState {
	case AsyncStateLoading:
		asyncState.Action(ActionResetJob)
	case AsyncStateError:
		asyncState.Action(ActionStartJob)
	case AsyncStateSuccess:
		asyncState.Action(ActionStartJob)
	default:
		asyncState.Action(ActionStartJob)
	}

	return ui.Screen("jobs", "Jobs",
		ui.VStack(
			ui.HStack(
				ui.Button("開始").Action(ActionStartJob),
				ui.Button("失敗").Action(ActionFailJob),
				ui.Button("成功").Action(ActionResetJob),
			).Spacing(8),
			asyncState,
		).Spacing(12),
	)
}

func extractBoolValue(event schema.Event) (bool, bool) {
	if event.Payload != nil && event.Payload.Bool != nil {
		return *event.Payload.Bool, true
	}

	value := strings.TrimSpace(strings.ToLower(event.Value))
	switch value {
	case "true", "1", "on", "yes":
		return true, true
	case "false", "0", "off", "no":
		return false, true
	default:
		return false, false
	}
}

func extractNumberValue(event schema.Event) (float64, bool) {
	if event.Payload != nil && event.Payload.Number != nil {
		return *event.Payload.Number, true
	}
	return 0, false
}
