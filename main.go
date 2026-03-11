package main

func main() {
	logger := logger()
	logger.Info("Initialized logger.")
	tvSources := []string{"~/Downloads/The.Expanse", "~/Downloads/TV"}
	moviesJob := NewSyncJob(WithDestinations(map[string][]string{
		"/mnt/trahan-nas/TV": tvSources,
	}))
	logger.Info("Created sync job with ID", "jobId", moviesJob.GetId())
	moviesJob.SyncSources()

}
