package bramble

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/99designs/gqlgen/graphql"
)

var probeIDRe = regexp.MustCompile(`"([^"]+)"`)

func probeIDs(q string) []string {
	start := strings.Index(q, "[")
	end := strings.Index(q, "]")
	var ids []string
	for _, m := range probeIDRe.FindAllStringSubmatch(q[start:end], -1) {
		ids = append(ids, m[1])
	}
	return ids
}

func probeQuery(r *http.Request) string {
	b, _ := io.ReadAll(r.Body)
	var req struct{ Query string }
	json.Unmarshal(b, &req)
	return req.Query
}

func TestZZProbePartial(t *testing.T) {
	for _, mode := range []string{"array", "single"} {
		mode := mode
		t.Run(mode, func(t *testing.T) {
			bBoundary := `movies(ids: [ID!]!): [Movie]! @boundary`
			if mode == "single" {
				bBoundary = `movie(id: ID!): Movie @boundary`
			}
			a := testService{
				schema: `directive @boundary on OBJECT | FIELD_DEFINITION
				type Movie @boundary { id: ID! title: String }
				type Person @boundary { id: ID! name: String }
				type Query { movies: [Movie!]! movie(id: ID!): Movie @boundary people(ids: [ID!]!): [Person]! @boundary }`,
				handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					q := probeQuery(r)
					t.Logf("A <- %s", q)
					if strings.Contains(q, "people(") {
						var out []string
						for _, id := range probeIDs(q) {
							out = append(out, fmt.Sprintf(`{"_bramble_id":%q,"_bramble__typename":"Person","name":"N%s"}`, id, id))
						}
						w.Write([]byte(`{"data":{"_result":[` + strings.Join(out, ",") + `]}}`))
						return
					}
					var out []string
					for _, id := range []string{"1", "2", "3", "2"} {
						out = append(out, fmt.Sprintf(`{"_bramble_id":%q,"_bramble__typename":"Movie","title":"T%s"}`, id, id))
					}
					w.Write([]byte(`{"data":{"movies":[` + strings.Join(out, ",") + `]}}`))
				}),
			}
			b := testService{
				schema: `directive @boundary on OBJECT | FIELD_DEFINITION
				type Movie @boundary { id: ID! rating: Int reviews: [Review] }
				type Review { body: String author: Person }
				type Person @boundary { id: ID! }
				type Query { ` + bBoundary + ` people(ids: [ID!]!): [Person]! @boundary }`,
				handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					q := probeQuery(r)
					t.Logf("B <- %s", q)
					mv := func(id string) string {
						rating := "5"
						if id == "2" {
							rating = "null"
						}
						return fmt.Sprintf(`{"_bramble_id":%q,"_bramble__typename":"Movie","rating":%s,"reviews":[{"author":{"_bramble_id":"p%s","_bramble__typename":"Person"}}]}`, id, rating, id)
					}
					if mode == "array" {
						var out []string
						var errs []string
						for i, id := range probeIDs(q) {
							out = append(out, mv(id))
							if id == "2" {
								errs = append(errs, fmt.Sprintf(`{"message":"rating unavailable","path":["_result",%d,"rating"]}`, i))
							}
						}
						w.Write([]byte(`{"data":{"_result":[` + strings.Join(out, ",") + `]},"errors":[` + strings.Join(errs, ",") + `]}`))
						return
					}
					re := regexp.MustCompile(`(_\d+): movie\(id: "([^"]+)"\)`)
					var out []string
					var errs []string
					for _, m := range re.FindAllStringSubmatch(q, -1) {
						out = append(out, fmt.Sprintf(`%q:%s`, m[1], mv(m[2])))
						if m[2] == "2" {
							errs = append(errs, fmt.Sprintf(`{"message":"rating unavailable","path":[%q,"rating"]}`, m[1]))
						}
					}
					w.Write([]byte(`{"data":{` + strings.Join(out, ",") + `},"errors":[` + strings.Join(errs, ",") + `]}`))
				}),
			}
			f := &queryExecutionFixture{
				services: []testService{a, b},
				query:    `{ movies { title rating reviews { author { name } } } }`,
			}
			es := f.setup(t)
			f.run(t, es, func(t *testing.T, resp *graphql.Response) {
				t.Logf("DATA %s", string(resp.Data))
				for _, e := range resp.Errors {
					t.Logf("ERR %q path=%v", e.Message, e.Path)
				}
			})
		})
	}
}
