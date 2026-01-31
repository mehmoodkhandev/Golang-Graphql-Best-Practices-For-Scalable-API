go mod init github.com/mehmoodkhandev/gql-mongodb

go get github.com/99designs/gqlgen

go mod tidy

 printf '// +build tools\n\npackage tools\n\nimport _ "github.com/99designs/gqlgen"\n' | gofmt > tools.go
[yeh library runtime code ke liye nahi,
lekin project ka tool hai,
isko mat delete karna.” id using the library in the code dont use this if not using and need from the terminal then use this]

go run github.com/99designs/gqlgen init it build the graphql structure for you


now make the schema.gql file ready according to your choice as i made in the schema.graphqls

go run github.com/99designs/gqlgen generate [it generate hte all code for you]

Now 

Now make the data base connection connect the code 

then make the Repository.go for your module add all the code according to the resolvers you made



