package handle

import (
	"fmt"
	"log/slog"

	"sap-gui-mcp/sapgui"
)

func calendarSelectDateDirect(req pipeWorkerRequest, elementID, date string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}
	component, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find calendar %s: %w", elementID, err)
	}
	defer component.Release()

	calendar := sapgui.NewGuiCalendarFromComponent(component)

	if err := calendar.SetFocusDate(date); err != nil {
		return fmt.Errorf("set calendar focus date %s on %s: %w", date, elementID, err)
	}
	if err := calendar.SetSelectionInterval(date); err != nil {
		return fmt.Errorf("set calendar selection interval %s on %s: %w", date, elementID, err)
	}
	slog.Info("Pipe worker selected SAP GUI calendar date",
		"element_id", responseElementID(elementID),
		"date", date,
	)
	return nil
}

func calendarSelectRangeDirect(req pipeWorkerRequest, elementID, from, to string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}
	component, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find calendar %s: %w", elementID, err)
	}
	defer component.Release()

	calendar := sapgui.NewGuiCalendarFromComponent(component)

	if err := calendar.SelectRange(from, to); err != nil {
		return fmt.Errorf("select calendar range %s-%s on %s: %w", from, to, elementID, err)
	}
	slog.Info("Pipe worker selected SAP GUI calendar range",
		"element_id", responseElementID(elementID),
		"from", from,
		"to", to,
	)
	return nil
}

func calendarSelectMonthDirect(req pipeWorkerRequest, elementID string, month, year int) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}
	component, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find calendar %s: %w", elementID, err)
	}
	defer component.Release()

	calendar := sapgui.NewGuiCalendarFromComponent(component)

	if err := calendar.SelectMonth(int32(month), int32(year)); err != nil {
		return fmt.Errorf("select calendar month %d/%d on %s: %w", month, year, elementID, err)
	}
	slog.Info("Pipe worker selected SAP GUI calendar month",
		"element_id", responseElementID(elementID),
		"month", month,
		"year", year,
	)
	return nil
}

func calendarSelectWeekDirect(req pipeWorkerRequest, elementID string, week, year int) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}
	component, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find calendar %s: %w", elementID, err)
	}
	defer component.Release()

	calendar := sapgui.NewGuiCalendarFromComponent(component)

	if err := calendar.SelectWeek(int32(week), int32(year)); err != nil {
		return fmt.Errorf("select calendar week %d/%d on %s: %w", week, year, elementID, err)
	}
	slog.Info("Pipe worker selected SAP GUI calendar week",
		"element_id", responseElementID(elementID),
		"week", week,
		"year", year,
	)
	return nil
}

func texteditSetPartDirect(req pipeWorkerRequest, elementID string, part int, value string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}
	component, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find textedit %s: %w", elementID, err)
	}
	defer component.Release()

	textedit := sapgui.NewGuiTexteditFromComponent(component)

	partCount, err := textedit.NumberOfUnprotectedTextParts()
	if err != nil {
		return fmt.Errorf("get textedit unprotected part count for %s: %w", elementID, err)
	}
	if part < 0 || part >= int(partCount) {
		return fmt.Errorf("textedit part %d out of range for %s: unprotected part count is %d", part, elementID, partCount)
	}
	_, err = textedit.SetUnprotectedTextPart(int32(part), value)
	if err != nil {
		return fmt.Errorf("set textedit part %d for %s: %w", part, elementID, err)
	}
	slog.Info("Pipe worker set SAP GUI textedit part",
		"element_id", responseElementID(elementID),
		"part", part,
	)
	return nil
}

func texteditPressF4Direct(req pipeWorkerRequest, elementID string) error {
	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}
	component, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find textedit %s: %w", elementID, err)
	}
	defer component.Release()

	textedit := sapgui.NewGuiTexteditFromComponent(component)

	if err := textedit.PressF4(); err != nil {
		return fmt.Errorf("press F4 on textedit %s: %w", elementID, err)
	}
	slog.Info("Pipe worker pressed F4 on SAP GUI textedit",
		"element_id", responseElementID(elementID),
	)
	return nil
}
