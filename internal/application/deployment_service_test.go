package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/pyshx/deployments-service/internal/application"
	"github.com/pyshx/deployments-service/internal/domain/deployment"
)

// fakeRepo is a hand-rolled stub so the service tests stay in-memory and don't
// touch SQLite. It records the last filter it saw for assertions.
type fakeRepo struct {
	listResult []deployment.Deployment
	listErr    error
	getResult  deployment.Deployment
	getErr     error

	lastFilter deployment.ListFilter
	listCalls  int
	getCalls   int
}

func (r *fakeRepo) List(_ context.Context, f deployment.ListFilter) ([]deployment.Deployment, error) {
	r.listCalls++
	r.lastFilter = f
	return r.listResult, r.listErr
}

func (r *fakeRepo) Get(_ context.Context, _ string) (deployment.Deployment, error) {
	r.getCalls++
	return r.getResult, r.getErr
}

func TestList_RejectsUnknownStatusBeforeHittingRepo(t *testing.T) {
	repo := &fakeRepo{}
	svc := application.NewDeploymentService(repo)

	_, err := svc.List(context.Background(), application.ListInput{Status: "exploded"})

	if !errors.Is(err, deployment.ErrInvalidStatus) {
		t.Fatalf("want ErrInvalidStatus, got %v", err)
	}
	if repo.listCalls != 0 {
		t.Fatalf("repo should not be queried for an invalid status, got %d calls", repo.listCalls)
	}
}

func TestList_PassesValidFiltersThrough(t *testing.T) {
	repo := &fakeRepo{}
	svc := application.NewDeploymentService(repo)

	_, err := svc.List(context.Background(), application.ListInput{
		Service: "billing-api",
		Status:  string(deployment.StatusFailed),
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := deployment.ListFilter{Service: "billing-api", Status: deployment.StatusFailed, Limit: 10}
	if repo.lastFilter != want {
		t.Fatalf("filter passed to repo = %+v, want %+v", repo.lastFilter, want)
	}
}

func TestList_EmptyStatusIsNotAFilter(t *testing.T) {
	repo := &fakeRepo{}
	svc := application.NewDeploymentService(repo)

	if _, err := svc.List(context.Background(), application.ListInput{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.lastFilter.Status != "" {
		t.Fatalf("empty status should stay empty, got %q", repo.lastFilter.Status)
	}
}

func TestGet_BlankIDIsNotFoundWithoutQueryingRepo(t *testing.T) {
	repo := &fakeRepo{}
	svc := application.NewDeploymentService(repo)

	_, err := svc.Get(context.Background(), "")

	if !errors.Is(err, deployment.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if repo.getCalls != 0 {
		t.Fatalf("repo should not be queried for a blank id, got %d calls", repo.getCalls)
	}
}
