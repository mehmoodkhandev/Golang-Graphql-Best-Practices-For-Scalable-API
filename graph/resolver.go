package graph

import "github.com/mehmoodkhandev/gql-mongodb/database"

type Resolver struct {
	JobRepo database.JobRepository
}
