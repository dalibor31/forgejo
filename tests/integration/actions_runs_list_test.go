// Copyright 2025 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: GPL-3.0-or-later

package integration

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	actions_model "forgejo.org/models/actions"
	repo_model "forgejo.org/models/repo"
	"forgejo.org/models/unittest"
	user_model "forgejo.org/models/user"
	"forgejo.org/tests"

	"github.com/stretchr/testify/assert"
)

func TestActionRunsList(t *testing.T) {
	defer unittest.OverrideFixtures("tests/integration/fixtures/TestActionRunsList")()
	defer tests.PrepareTestEnv(t)()

	req := NewRequest(t, "GET", "/user5/repo4/actions")
	resp := MakeRequest(t, req, http.StatusOK)

	htmlDoc := NewHTMLParser(t, resp.Body)

	runDescriptions := htmlDoc.Find(".run-list .flex-item-body")

	allWhitespacePattern := regexp.MustCompile(`\s+`)

	assert.Equal(t, 8, runDescriptions.Length())

	assert.Contains(t, allWhitespacePattern.ReplaceAllString(runDescriptions.Eq(0).Text(), " "),
		"dispatch.yaml #210 - Run of commit dc67f0a1a0 triggered by user29")
	assert.Equal(t, "/user5/repo4/commit/dc67f0a1a0dc2417cd0b1a9f0b95e2e5d91876e9",
		runDescriptions.Eq(0).Find("a").Eq(0).AttrOr("href", ""))
	assert.Equal(t, "/user29",
		runDescriptions.Eq(0).Find("a").Eq(1).AttrOr("href", ""))

	assert.Contains(t, allWhitespacePattern.ReplaceAllString(runDescriptions.Eq(1).Text(), " "),
		"scheduled.yaml #209 - Scheduled run of commit 64357baca8")
	assert.Equal(t, "/user5/repo4/commit/64357baca84bfff631e7dfae5a3433b26d005646",
		runDescriptions.Eq(1).Find("a").Eq(0).AttrOr("href", ""))

	assert.Contains(t, allWhitespacePattern.ReplaceAllString(runDescriptions.Eq(2).Text(), " "),
		"test.yaml #192 - Commit c2d72f5484 pushed by user1")
	assert.Equal(t, "/user5/repo4/commit/c2d72f548424103f01ee1dc02889c1e2bff816b0",
		runDescriptions.Eq(2).Find("a").Eq(0).AttrOr("href", ""))
	assert.Equal(t, "/user1",
		runDescriptions.Eq(2).Find("a").Eq(1).AttrOr("href", ""))
}

func TestActionRunsListRunRemoval(t *testing.T) {
	user2 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
	repo1 := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1, OwnerID: user2.ID})
	repo62 := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 62, OwnerID: user2.ID})
	session := loginUser(t, user2.Name)

	t.Run("Run removed", func(t *testing.T) {
		defer unittest.OverrideFixtures("tests/integration/fixtures/TestActionRunsListRunRemoval")()
		defer tests.PrepareTestEnv(t)()

		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: 34901})
		job := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunJob{RunID: run.ID})
		unittest.AssertCount(t, &actions_model.ActionArtifact{RunID: run.ID}, 2)
		runner := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: 41601})

		requestURL := fmt.Sprintf("/%s/actions/runs/%d/delete", repo1.FullName(), run.Index)
		request := NewRequest(t, "POST", requestURL)
		response := session.MakeRequest(t, request, http.StatusOK)
		assert.JSONEq(t, `{"redirect":""}`, strings.TrimSuffix(response.Body.String(), "\n"))

		unittest.AssertNotExistsBean(t, &actions_model.ActionRun{ID: run.ID})
		unittest.AssertNotExistsBean(t, &actions_model.ActionRunJob{ID: job.ID})
		unittest.AssertCount(t, &actions_model.ActionArtifact{
			RunID:  run.ID,
			Status: int64(actions_model.ArtifactStatusPendingDeletion),
		}, 2)
		unittest.AssertNotExistsBean(t, &actions_model.ActionRunner{ID: runner.ID})
	})

	t.Run("Error if run has not completed", func(t *testing.T) {
		defer unittest.OverrideFixtures("tests/integration/fixtures/TestActionRunsListRunRemoval")()
		defer tests.PrepareTestEnv(t)()

		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: 34902})

		requestURL := fmt.Sprintf("/%s/actions/runs/%d/delete", repo1.FullName(), run.Index)
		request := NewRequest(t, "POST", requestURL)
		response := session.MakeRequest(t, request, http.StatusInternalServerError)
		assert.JSONEq(t, `{"errorMessage":"Could not delete run.", "renderFormat":"html"}`,
			strings.TrimSuffix(response.Body.String(), "\n"))

		// Verify that the run still exists.
		unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: run.ID})
	})

	t.Run("No action if run does not belong to repository", func(t *testing.T) {
		defer unittest.OverrideFixtures("tests/integration/fixtures/TestActionsAPIDeleteActionRun")()
		defer tests.PrepareTestEnv(t)()

		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: 34901})

		requestURL := fmt.Sprintf("/%s/actions/runs/%d/delete", repo62.FullName(), run.Index)
		request := NewRequest(t, "POST", requestURL)
		response := session.MakeRequest(t, request, http.StatusOK)
		assert.JSONEq(t, `{"redirect":""}`, strings.TrimSuffix(response.Body.String(), "\n"))

		// Verify that the run still exists.
		unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: run.ID})
	})

	t.Run("No action if run does not exist", func(t *testing.T) {
		defer tests.PrepareTestEnv(t)()

		unittest.AssertNotExistsBean(t, &actions_model.ActionRun{Index: 260871})

		requestURL := fmt.Sprintf("/%s/actions/runs/%d/delete", repo1.FullName(), 260871)
		request := NewRequest(t, "POST", requestURL)
		response := session.MakeRequest(t, request, http.StatusOK)
		assert.JSONEq(t, `{"redirect":""}`, strings.TrimSuffix(response.Body.String(), "\n"))
	})

	t.Run("Removal requires permissions", func(t *testing.T) {
		defer unittest.OverrideFixtures("tests/integration/fixtures/TestActionRunsListRunRemoval")()
		defer tests.PrepareTestEnv(t)()

		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: 34901})

		requestURL := fmt.Sprintf("/%s/actions/runs/%d/delete", repo1.FullName(), run.Index)
		request := NewRequest(t, "POST", requestURL)
		MakeRequest(t, request, http.StatusNotFound)

		// Verify that run still exists
		unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: run.ID})
	})
}
