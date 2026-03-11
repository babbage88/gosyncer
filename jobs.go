package main

import (
	"context"

	"github.com/google/uuid"
)

type Option func(*SyncJob)

type SyncJob struct {
	Id          uuid.UUID           `json:"id"`
	Destination map[string][]string `json:"destinations"`
}

func NewSyncJob(options ...Option) *SyncJob {
	job := &SyncJob{
		Id:          uuid.New(),
		Destination: make(map[string][]string),
	}
	for _, option := range options {
		option(job)
	}
	return job
}

func WithDestinations(destinations map[string][]string) Option {
	return func(job *SyncJob) {
		job.Destination = destinations
	}
}

func (job *SyncJob) AddDestination(source string, targets []string) {
	job.Destination[source] = targets
}

func (job *SyncJob) GetDestinations() map[string][]string {
	return job.Destination
}

func (job *SyncJob) GetId() uuid.UUID {
	return job.Id
}

func (job *SyncJob) SyncSources() {
	for source, targets := range job.Destination {
		for _, target := range targets {
			executeRsyncCommand(context.Background(), source, target)
		}
	}
}
