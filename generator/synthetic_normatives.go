package generator

import (
	"strconv"
	"strings"

	"github.com/treporting/trace/storage"
)

// The clauses of a release's normative documents, n1.
//
//	Built after the hazards, the user's counts of 2026-10-18: three
//	standards up to small and fifteen from medium - modules, the way SYS.1
//	has a module per function - of five clauses each (SyntheticSizeSet.
//	Standards, ClausesPerStandard), and each clause addressed by one or two
//	requirements:
//
//	    standard s, clause c     1 + (s+c)%2 requirements
//
//	A clause's first requirement is at the level of its place among the
//	clauses, r1 to r7 and round again, its second at the next level - so
//	every level addresses some clause. Within a level the clauses take the
//	requirements in the order the trees made them, one after the other.
//	Counted and not drawn, so every release has the same clauses over the
//	same requirements; no serial is taken from the running object id.
//
//	Neutral names - standard 1 to 3, "Standard 1 clause 3" - and no text of
//	any standard. Which standards a project meets is its own choice, a list
//	of them, and not the process's: the name of a standard is its module,
//	in the data. A template taken from selected paragraphs of a real
//	standard - ISO 26262 - would replace these names and no code.
const (
	normativeLevel    = "n1"
	normativeLevels   = 7
	normativeLabel    = "Standard "
	normativeClause   = " clause "
	normativeCategory = "Normative"
	clauseApplicable  = "applicable"
	clauseTailored    = "tailored"
)

// addressedByClause is how many requirements address clause c of standard
// s, both counted from one.
// @implements SR_45@2.2.1
func addressedByClause(spec, clause int) int { return 1 + (spec+clause)%2 }

// BuildNormatives adds the clauses of a release.
// @implements SR_20@2.2.1, SR_21@3.1.1, SR_42@6.1.1, SR_45@2.2.1, SR_46@1.2.1, SR_47@2.2.1, SR_50@2.2.1
func (b *levelBuilder) BuildNormatives(release *storage.Release, ctx buildContext) {

	//	the requirements of each level, in the order the trees made them
	byLevel := map[string][]*storage.EdgedbRequirement{}
	seen := map[*storage.EdgedbRequirement]bool{}
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true
		byLevel[r.Level] = append(byLevel[r.Level], r)
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	for _, r := range release.Requirements {
		walk(r)
	}

	taken := map[string]int{}
	nth := 0
	level := configuredLevel(normativeLevel)
	for spec := 1; spec <= ctx.sizes.Standards; spec++ {
		prefix := storage.ObjectKeyPrefix(normativeLevel + "S" + strconv.Itoa(spec))
		module := strings.ReplaceAll(level.Module, "{standard}", strconv.Itoa(spec))

		//	one artifact a standard, at 0.1, in the first release - a
		//	standard does not change, the user's rule
		b.registerOwn(ctx, level.Store, module, strings.ReplaceAll(level.Path, "{standard}", strconv.Itoa(spec)),
			normativeLevel, normativeCategory, prefix, false)

		for clause := 1; clause <= ctx.sizes.ClausesPerStandard; clause++ {

			n := &storage.EdgedbNormative{
				Organization: ctx.organization,
				Project:      ctx.rproject,
				System:       level.Store,
				ModuleID:     module,
				Revision:     ctx.revision,
				Version:      ctx.version,
				Release:      ctx.baseline,
				ModulePrefix: prefix,
				ObjectID:     int64(clause),
				ObjectKey:    storage.ObjectKeyOf(prefix, int64(clause)),
				ObjectText:   normativeLabel + strconv.Itoa(spec) + normativeClause + strconv.Itoa(clause),
				Category:     normativeCategory,
				Level:        normativeLevel,
			}

			for i := 0; i < addressedByClause(spec, clause); i++ {
				level := "r" + strconv.Itoa(1+(nth+i)%normativeLevels)
				pool := byLevel[level]
				if len(pool) == 0 {
					continue
				}
				r := pool[taken[level]%len(pool)]
				taken[level]++
				n.Requirements = append(n.Requirements, r)
			}
			//	its own state, not one of the requirements that address it:
			//	the last clause of a standard is tailored, the others apply
			state := clauseApplicable
			if clause == ctx.sizes.ClausesPerStandard {
				state = clauseTailored
			}
			n.Status = "Status = " + state
			n.MStatus = state
			nth++

			release.Normatives = append(release.Normatives, n)
			b.data.Normatives = append(b.data.Normatives, n)
		}
	}
}
