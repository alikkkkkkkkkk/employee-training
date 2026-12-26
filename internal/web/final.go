package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"

	"employee-training/internal/store"
	"employee-training/internal/training"
)

func (s session) signSubmission(courseID int, nonce string) []byte {
	mac := hmac.New(sha256.New, []byte(s.signingKey))
	mac.Write([]byte(strconv.Itoa(courseID) + ":" + nonce))
	return mac.Sum(nil)
}

func (s session) newSubmission(courseID int) string {
	nonce := rand.Text()
	return nonce + "." + hex.EncodeToString(s.signSubmission(courseID, nonce))
}

func (s session) verifySubmission(courseID int, value string) (string, bool) {
	nonce, tag, ok := strings.Cut(value, ".")
	signature, err := hex.DecodeString(tag)
	return nonce, ok && nonce != "" && err == nil && hmac.Equal(signature, s.signSubmission(courseID, nonce))
}

func (a *app) final(w http.ResponseWriter, r *http.Request, s session) {
	p, err := a.store.Progress(s.user.ID)
	if err != nil {
		fail(w, err)
		return
	}
	if !p.FinalOpen() {
		learningError(w, store.ErrLocked)
		return
	}
	v := view{User: s.user, CSRF: s.csrf, Progress: p, AttemptsLeft: training.FinalLimit - p.Final.Attempts}
	if !p.Final.Completed() && !p.Final.Exhausted() {
		v.Submission = s.newSubmission(1)
		v.Questions = quizQuestions("final", training.Final)
	}
	render(w, "final", v)
}

func (a *app) submitFinal(w http.ResponseWriter, r *http.Request, s session) {
	nonce, ok := s.verifySubmission(1, r.PostForm.Get("submission"))
	if !ok {
		http.Error(w, "Недействительная форма итогового теста", http.StatusBadRequest)
		return
	}
	score, err := quizScore("final", training.Final, r.PostForm)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := a.store.RecordFinal(s.user.ID, nonce, score); err != nil {
		learningError(w, err)
		return
	}
	http.Redirect(w, r, "/final", http.StatusSeeOther)
}
