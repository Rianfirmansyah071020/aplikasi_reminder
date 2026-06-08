package service

import (
	"errors"
	"manajemen_message/model"
	"manajemen_message/repository"
	"time"
)

const StatusPending = "pending"

// truncateToDate memakai local date agar perhitungan H-1/H-3 tidak bergeser oleh jam.
func truncateToDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func diffInDays(a, b time.Time) int {
	return int(truncateToDate(a).Sub(truncateToDate(b)).Hours() / 24)
}

func normalizeContactIDs(req model.CreateReminderRequest) []int {
	seen := map[int]bool{}
	var ids []int
	if req.IDContact > 0 {
		seen[req.IDContact] = true
		ids = append(ids, req.IDContact)
	}
	for _, id := range req.IDContacts {
		if id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

func reminderOffsets(total int, diff int) []int {
	if total <= 0 {
		total = 1
	}
	if total > 365 {
		total = 365
	}
	maxPre := total - 1
	if maxPre > diff {
		maxPre = diff
	}
	var offsets []int
	for j := maxPre; j >= 1; j-- {
		offsets = append(offsets, j)
	}
	offsets = append(offsets, 0)
	return offsets
}

func GenerateReminders(req model.CreateReminderRequest, instansiRepo *repository.InstansiRepository) ([]model.Reminder, error) {
	instansi, found, err := instansiRepo.GetByID(int64(req.InstansiID))
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errors.New("instansi tidak ditemukan")
	}

	contactIDs := normalizeContactIDs(req)
	if len(contactIDs) == 0 {
		return nil, errors.New("minimal satu contact wajib dipilih")
	}

	if req.AutoGenerateCount <= 0 {
		req.AutoGenerateCount = 1
	}
	if req.IntervalHari <= 0 {
		req.IntervalHari = 1
	}

	namaInstansi := instansi.NamaInstansi
	today := truncateToDate(time.Now())
	var reminders []model.Reminder

	for _, contactID := range contactIDs {
		for i := 0; i < req.JumlahPengulangan; i++ {
			mainDate := req.TanggalMulai.AddDate(0, 0, i*req.IntervalHari)
			diff := diffInDays(mainDate, today)
			if diff < 0 {
				continue
			}

			for _, offset := range reminderOffsets(req.AutoGenerateCount, diff) {
				scheduleDate := mainDate.AddDate(0, 0, -offset)
				if truncateToDate(scheduleDate).Before(today) {
					continue
				}
				reminders = append(reminders, model.Reminder{
					IDContact:          contactID,
					InstansiID:         req.InstansiID,
					PesanReminder:      BuildReminderMessage(req.Pesan, namaInstansi, mainDate, offset),
					WaktuKirimReminder: scheduleDate,
					StatusReminder:     StatusPending,
				})
			}
		}
	}

	return reminders, nil
}
