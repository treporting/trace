//	eslint for the viewer, as narrow as it can be and still useful
//
//	Two rules carry this: no-unused-vars and no-undef. They are what the Go
//	side gets from the compiler and the viewers got from nothing at all.
//
//	no-unused-vars found the fault that prompted this file: onSelect is handed
//	(eventKey, event), the two parameters of handleSelectNavItem were named the
//	other way round, and the second one was never read. The code worked and
//	said the opposite of what it did - no test catches that, because the
//	behaviour was right.
//
//	no-undef catches an icon that does not exist. react-icons exports nothing
//	for a misspelt name, so the import is undefined and React throws when it
//	renders it; webpack says nothing at all.
//
//	The two react rules are not style. Without them no-unused-vars reports
//	every component that is only ever used inside JSX - which is all of them.
import globals from "globals";
import react from "eslint-plugin-react";

export default [
	{
		files: ["src/**/*.js"],
		languageOptions: {
			ecmaVersion: 2022,
			sourceType: "module",
			parserOptions: { ecmaFeatures: { jsx: true } },
			//	VIEWER_BUILD is webpack's, not the browser's
			//
			//	DefinePlugin replaces it with a literal at build time, so it
			//	never exists as a variable and eslint would call every use of
			//	it undefined. Declared here rather than silenced at the use.
			globals: { ...globals.browser, VIEWER_BUILD: "readonly" },
		},
		plugins: { react },
		rules: {
			"no-undef": "error",
			//	after-used: a parameter before one that is read stays, because
			//	dropping it would move the others. An unused last one is the
			//	finding.
			"no-unused-vars": ["error", { args: "after-used", argsIgnorePattern: "^_" }],
			//	a variable read in its own initialiser
			//
			//	Go's compiler refuses "x := f(x)" and this is the same mistake
			//	in a language that does not. On 2026-10-10 a bulk rename turned
			//	"const view = viewFor(mode, this.state.selectedView, feature)"
			//	into "const view = viewFor(mode, view, feature)". const makes
			//	that a ReferenceError, but the build transpiles it to var, so
			//	the argument was undefined instead and the function answered
			//	"table" for every tab - no chart was drawn anywhere, and
			//	nothing said so. no-undef does not see it: the name is in
			//	scope, it is only not initialised yet.
			//
			//	functions and classes are left out of it: both hoist, and using
			//	one above its declaration is ordinary here.
			"no-use-before-define": ["error", { functions: false, classes: false, variables: true }],
			"react/jsx-uses-react": "error",
			"react/jsx-uses-vars": "error",
		},
	},
];
