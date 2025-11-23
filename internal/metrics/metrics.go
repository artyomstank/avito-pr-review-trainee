package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	HTTPRequestsTotal    prometheus.Counter
	HTTPRequestDuration  prometheus.Histogram
	HTTPInFlightRequests prometheus.Gauge

	PRsCreatedTotal             prometheus.Counter
	PRsMergedTotal              prometheus.Counter
	PRsReassignedTotal          prometheus.Counter
	PRsNoReviewerAvailableTotal prometheus.Counter

	DatabaseQueryDuration prometheus.Histogram
	DatabaseErrorsTotal   prometheus.Counter

	UsersActiveTotal prometheus.Gauge
	TeamsTotal       prometheus.Gauge

	PRsTotal           prometheus.Counter
	PRsOpenCount       prometheus.Gauge
	PRsMergedCount     prometheus.Gauge
	AssignmentsPerUser prometheus.Gauge
	ReviewsPerUser     prometheus.Gauge
	OperationDuration  prometheus.Histogram
	APIErrors          prometheus.Counter
	DBErrors           prometheus.Counter
	TeamSizeHistogram  prometheus.Histogram
	ActiveUsersRatio   prometheus.Gauge
}

func New() *Metrics {
	m := &Metrics{
		HTTPRequestsTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests (labels: handler, method, status)",
		}),
		HTTPRequestDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds (labels: handler, method)",
			Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
		}),
		HTTPInFlightRequests: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "http_in_flight_requests",
			Help: "Number of in-flight HTTP requests (labels: handler)",
		}),

		PRsCreatedTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "pull_request_created_total",
			Help: "Total pull requests created",
		}),
		PRsMergedTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "pull_request_merged_total",
			Help: "Total pull requests merged",
		}),
		PRsReassignedTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "pull_request_reassigned_total",
			Help: "Total pull requests reassigned",
		}),
		PRsNoReviewerAvailableTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "pull_request_no_reviewer_available_total",
			Help: "Total attempts to create PR without available reviewers",
		}),

		DatabaseQueryDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "db_query_duration_seconds",
			Help:    "Database query duration in seconds (labels: query_type, handler)",
			Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5},
		}),
		DatabaseErrorsTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "database_errors_total",
			Help: "Total database errors",
		}),

		UsersActiveTotal: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "users_active_total",
			Help: "Current count of active users",
		}),
		TeamsTotal: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "teams_total",
			Help: "Current count of teams",
		}),

		PRsTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "pr_total",
			Help: "Total number of pull requests created",
		}),
		PRsOpenCount: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "pr_open_count",
			Help: "Current count of open PRs",
		}),
		PRsMergedCount: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "pr_merged_count",
			Help: "Current count of merged PRs",
		}),
		AssignmentsPerUser: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "assignments_per_user",
			Help: "Number of times user was assigned as reviewer",
		}),
		ReviewsPerUser: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "reviews_per_user",
			Help: "Number of PRs where user is reviewer",
		}),
		OperationDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "operation_duration_seconds",
			Help:    "Duration of API operations in seconds",
			Buckets: prometheus.DefBuckets,
		}),
		APIErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "api_errors_total",
			Help: "Total API errors",
		}),
		DBErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "db_errors_total",
			Help: "Total database errors",
		}),
		TeamSizeHistogram: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "team_size",
			Help:    "Distribution of team sizes",
			Buckets: []float64{1, 2, 3, 5, 10, 20, 50},
		}),
		ActiveUsersRatio: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "active_users_ratio",
			Help: "Ratio of active to total users",
		}),
	}

	prometheus.MustRegister(
		m.HTTPRequestsTotal,
		m.HTTPRequestDuration,
		m.HTTPInFlightRequests,
		m.PRsCreatedTotal,
		m.PRsMergedTotal,
		m.PRsReassignedTotal,
		m.PRsNoReviewerAvailableTotal,
		m.DatabaseQueryDuration,
		m.DatabaseErrorsTotal,
		m.UsersActiveTotal,
		m.TeamsTotal,
		m.PRsTotal,
		m.PRsOpenCount,
		m.PRsMergedCount,
		m.AssignmentsPerUser,
		m.ReviewsPerUser,
		m.OperationDuration,
		m.APIErrors,
		m.DBErrors,
		m.TeamSizeHistogram,
		m.ActiveUsersRatio,
	)

	return m
}

var globalMetrics *Metrics

func Init() *Metrics {
	globalMetrics = New()
	return globalMetrics
}

func Get() *Metrics {
	if globalMetrics == nil {
		globalMetrics = New()
	}
	return globalMetrics
}
