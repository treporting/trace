//	vitest for the viewer
//
//	jsdom, because one test renders a react-data-grid and reads the cells out
//	of it. The url tests need no dom; vitest starts the environment per file,
//	so they do not pay for it.
//
//	The JSX transform is written out here rather than taken from
//	@vitejs/plugin-react. The sources are .js files holding JSX - that is what
//	webpack hands to babel-loader with preset-react, and there is no babel
//	config file to read it from. The plugin, with its include set to .js, left
//	the tags untransformed and vite then said "make sure to name the file with
//	the .jsx extension"; renaming fourteen components to chase that is the
//	wrong end. So this asks vite's own transformer directly, and the rule it
//	applies is one line long and readable.
//
//	transformWithOxc and not transformWithEsbuild, since vitest 5 on
//	2026-10-11: vite 8 deprecated the esbuild one, it now wants esbuild
//	installed as a package of its own, and it says to migrate to this. lang
//	alone carries it - oxc answers with the automatic runtime, so there is
//	nothing to ask for twice. The option cannot go in the config's own oxc
//	field, which excludes lang and reads the extension instead; that is the
//	whole reason this plugin exists.
import { transformWithOxc } from "vite";
import { defineConfig } from "vitest/config";

const jsxInJs = {
	name: "jsx-in-js",
	//	before vite's own import analysis, which is what reads the tag and
	//	stops
	enforce: "pre",
	async transform(code, id) {
		if (!/\/src\/.*\.js$/.test(id)) {
			return null;
		}
		//	jsx, and the automatic runtime comes with it - a file that does not
		//	import React still works
		return transformWithOxc(code, id, { lang: "jsx" });
	},
};

export default defineConfig({
	plugins: [jsxInJs],
	//	the build counter webpack writes in; a test renders the app without it
	define: {
		VIEWER_BUILD: JSON.stringify("test"),
	},
	test: {
		environment: "jsdom",
		include: ["src/**/*.test.js"],
	},
});
