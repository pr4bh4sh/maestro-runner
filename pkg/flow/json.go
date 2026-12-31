package flow

import (
	"encoding/json"
	"fmt"
)

// UnmarshalStep deserializes a JSON step into the correct concrete Step type.
// It reads the "type" discriminator field first, then unmarshals into the
// appropriate struct — mirroring decodeStep in parser.go for YAML.
func UnmarshalStep(data []byte) (Step, error) {
	var envelope struct {
		Type StepType `json:"type"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, fmt.Errorf("unmarshal step type: %w", err)
	}
	if envelope.Type == "" {
		return nil, fmt.Errorf("missing \"type\" field in step JSON")
	}

	return unmarshalStepByType(envelope.Type, data)
}

//nolint:gocyclo
func unmarshalStepByType(stepType StepType, data []byte) (Step, error) {
	switch stepType {
	case StepTapOn:
		var s TapOnStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepDoubleTapOn:
		var s DoubleTapOnStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepLongPressOn:
		var s LongPressOnStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepTapOnPoint:
		var s TapOnPointStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepSwipe:
		var s SwipeStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepScroll:
		var s ScrollStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepScrollUntilVisible:
		var s ScrollUntilVisibleStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepBack:
		var s BackStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepHideKeyboard:
		var s HideKeyboardStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepAcceptAlert:
		var s AcceptAlertStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepIsKeyboardVisible:
		var s IsKeyboardVisibleStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepDismissAlert:
		var s DismissAlertStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepInputText:
		var s InputTextStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepInputRandom:
		var s InputRandomStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepEraseText:
		var s EraseTextStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepCopyTextFrom:
		var s CopyTextFromStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepPasteText:
		var s PasteTextStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepSetClipboard:
		var s SetClipboardStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepAssertVisible:
		var s AssertVisibleStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepAssertNotVisible:
		var s AssertNotVisibleStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepAssertTrue:
		var s AssertTrueStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepAssertCondition:
		var s AssertConditionStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepLaunchApp:
		var s LaunchAppStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepStopApp:
		var s StopAppStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepKillApp:
		var s KillAppStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepClearState:
		var s ClearStateStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepClearKeychain:
		var s ClearKeychainStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepSetPermissions:
		var s SetPermissionsStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepSetLocation:
		var s SetLocationStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepSetOrientation:
		var s SetOrientationStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepOpenLink:
		var s OpenLinkStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepOpenBrowser:
		var s OpenBrowserStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepPressKey:
		var s PressKeyStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepSleep:
		var s SleepStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepWaitForAnimationToEnd:
		var s WaitForAnimationToEndStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepTakeScreenshot:
		var s TakeScreenshotStep
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		s.StepType = stepType
		return &s, nil

	case StepDragAndDrop:
		var s DragAndDropStep
		if _, err := decodeInto(data, &s); err != nil {
			return nil, err
		}
		if err := s.finish(); err != nil {
			return nil, err
		}
		return &s, nil
	case StepSetDarkMode:
		return decodeInto(data, &SetDarkModeStep{})
	case StepSetAirplaneMode:
		return decodeInto(data, &SetAirplaneModeStep{})
	case StepToggleAirplaneMode:
		return decodeInto(data, &ToggleAirplaneModeStep{})
	case StepOpenNotifications:
		return decodeInto(data, &OpenNotificationsStep{})
	case StepResetPermissions:
		return decodeInto(data, &ResetPermissionsStep{})
	case StepEvalWebViewScript:
		return decodeInto(data, &EvalWebViewScriptStep{})
	case StepEvalBrowserScript:
		return decodeInto(data, &EvalBrowserScriptStep{})
	case StepSwitchTab:
		return decodeInto(data, &SwitchTabStep{})
	case StepCloseTab:
		return decodeInto(data, &CloseTabStep{})
	case StepGetConsoleLogs:
		return decodeInto(data, &GetConsoleLogsStep{})
	case StepClearConsoleLogs:
		return decodeInto(data, &ClearConsoleLogsStep{})
	case StepAssertNoJSErrors:
		return decodeInto(data, &AssertNoJSErrorsStep{})
	case StepMockNetwork:
		return decodeInto(data, &MockNetworkStep{})
	case StepSetNetworkConditions:
		return decodeInto(data, &SetNetworkConditionsStep{})

	// Only the YAML executor runs these: drivers have no script engine, and
	// pass assertScreenshot without comparing any image.
	// runWebViewScript reads its file on the server machine, which a network
	// caller must not be able to name; evalWebViewScript sends a script inline.
	case StepRunScript, StepEvalScript, StepAssertScreenshot, StepRunWebViewScript:
		return nil, fmt.Errorf("unsupported step type: %s (it runs only in a YAML flow)", stepType)

	// The AI steps parse, but no driver or executor runs them, in YAML flows
	// either. extractTextWithAI and assertNoDefectsWithAI fall to default.
	case StepAssertWithAI:
		return nil, fmt.Errorf("unsupported step type: %s (no driver runs AI steps)", stepType)

	default:
		return nil, fmt.Errorf("unsupported step type: %s", stepType)
	}
}

// decodeInto fills step from data, StepType included: it is the "type" key.
func decodeInto(data []byte, step Step) (Step, error) {
	if err := json.Unmarshal(data, step); err != nil {
		return nil, err
	}
	return step, nil
}

// MarshalJSON for Selector: if only Text is set, marshal as a plain string.
// Otherwise marshal as object.
func (s Selector) MarshalJSON() ([]byte, error) {
	if s.isTextOnly() {
		return json.Marshal(s.Text)
	}
	// Use alias to avoid infinite recursion
	type selectorAlias Selector
	return json.Marshal(selectorAlias(s))
}

// UnmarshalJSON for Selector: accept plain string or object.
func (s *Selector) UnmarshalJSON(data []byte) error {
	// Try string first
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		s.Text = text
		return nil
	}
	// Fall back to object
	type selectorAlias Selector
	var alias selectorAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*s = Selector(alias)
	return nil
}

// isTextOnly returns true if only the Text field is set (for compact JSON serialization).
func (s *Selector) isTextOnly() bool {
	return s.Text != "" &&
		s.ID == "" &&
		s.CSS == "" &&
		s.Width == 0 &&
		s.Height == 0 &&
		s.Tolerance == 0 &&
		s.Enabled == nil &&
		s.Selected == nil &&
		s.Checked == nil &&
		s.Focused == nil &&
		s.Index == "" &&
		s.Traits == "" &&
		s.ChildOf == nil &&
		s.Below == nil &&
		s.Above == nil &&
		s.LeftOf == nil &&
		s.RightOf == nil &&
		s.ContainsChild == nil &&
		len(s.ContainsDescendants) == 0 &&
		s.InsideOf == nil
}
