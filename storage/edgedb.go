// implements storage interface defined by extractors
//
// Design:
// The data can be stored using different storage-systems, e.g. using direct access to database or rest-api.
// The extractors define the storager-interface which is implemented here.
// If another storage-system becomes necessary than we adapt without changeing the extractors.
// The implementation for database access is a wrapper to the model.
//
// reminder which shouldn't be here:
//
//	@todo: may be move to model?
//	@todo: make test connection
package storage

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	gelclient "github.com/geldata/gel-go"
	"github.com/geldata/gel-go/gelcfg"
)

var name string = "storage.edgedb v0.1"

// Storage is the instance of gel the trace is written into.
//
// @implements SR_19@1.1.1
type Storage struct {
	verbose bool

	//	whether a link is written from both ends
	//
	//	Off by default, and that is the honest default: nothing reads a reverse
	//	link back. read_synthetic.go asks for parentOf, testedBy and resultOf;
	//	childOf, testFor and resultFor were written beside them and never read,
	//	which is half of every link statement - and the link phase of a small
	//	branch cost 48 minutes against the objects' ten.
	//
	//	On, each relation is stored from both ends. A reader that wants to walk
	//	upwards then finds it there instead of turning the downward table round
	//	in memory, and the price is one more round trip per link.
	//
	//	See SetBackReference.
	backReference bool

	name                 string
	cfgFileOptionsEdgedb string
	opts                 gelcfg.Options
	ctx                  context.Context
	client               *gelclient.Client
}

func New(verbose bool) *Storage {

	GetLogger().Info(". storage = '" + name + "'")

	var s Storage
	s.verbose = verbose
	s.name = name
	return &s
}

func (s *Storage) GetName() string {

	return s.name
}

// InitDatabases connects to the instance the options file names.
//
//	branch overrides the one in the file, where it is given. The file names the
//	instance and holds its password, so it belongs outside the repository and
//	is not a place to edit per run - and which branch to write is a decision of
//	the run, not of the machine: the generator writes a branch of its own so
//	that the one the file names is left alone.
//
//	Variadic, so that the five other commands that call this keep their call.
func (s *Storage) InitDatabases(cfgFileOptionsEdgedb string, branch ...string) (err error) {
	GetLogger().Info(". InitDatabases .. cfgFileOptionsEdgedb = " + cfgFileOptionsEdgedb)

	if cfgFileOptionsEdgedb == "" {
		return errors.New("missing cfgFileOptionsEdgedb")
	}

	file, err := os.ReadFile(filepath.Clean(cfgFileOptionsEdgedb))
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(file), &s.opts)
	if err != nil {
		return err
	}

	// opts from config leads to
	// 2023/02/08 13:41:21 gelclient.ClientConnectionFailedError: x509: certificate signed by unknown authority
	// so switch off
	// https://github.com/exasol/exasol-driver-go/issues/23
	s.opts.TLSOptions.SecurityMode = "insecure"

	if len(branch) > 0 && branch[0] != "" {
		GetLogger().Info(".. branch = " + branch[0] + ", instead of " + s.opts.Branch)
		s.opts.Branch = branch[0]

		//	Database is deprecated and Branch replaced it, but a file written
		//	for an older server sets both - and clearing it is what makes the
		//	override take: connutils.go reads Database first and its setBranch
		//	is first-wins ("if r.branch.val != nil { return nil }"), so a file
		//	with database=main and this override to testdata would connect to
		//	main. Measured: with this line the data lands in testdata and main
		//	stays at 0 rows.
		s.opts.Database = "" //nolint:staticcheck // deliberate, see above
	}

	s.ctx = context.Background()
	s.client, err = gelclient.CreateClient(s.opts)
	if err != nil {
		return err
	}

	//defer s.client.Close()
	//s.client.EnsureConnected(s.ctx)

	err = testConnect(s.ctx, s.client)
	return err
}

// test connect
func testConnect(ctx context.Context, client *gelclient.Client) (err error) {
	GetLogger().Info(". testConnect")

	var result string
	err = client.QuerySingle(ctx, "SELECT '.. got hello from gel'", &result)
	GetLogger().Info(result)

	return err
}

// SetBackReference says whether a link is written from both ends.
//
//	Off unless a caller asks. Every link function writes the downward direction
//	and, with this on, the upward one beside it: childOf beside parentOf,
//	testFor beside testedBy, resultFor beside resultOf, and the three trees of
//	Project, Baseline and Component likewise.
//
//	Nothing reads a reverse link today, so leaving it off writes half as many
//	statements and loses nothing. It is a switch and not a deletion because the upward direction is
//	a question the data can be asked, and a branch written with it can answer
//	it without a reader turning the downward table round.
func (s *Storage) SetBackReference(on bool) {

	s.backReference = on
}
