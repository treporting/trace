const path = require("path");
const webpack = require("webpack");
const HtmlWebPackPlugin = require("html-webpack-plugin");
module.exports = {
  // development, and only for `npm run dev`
  //
  //	`npm run build` passes --mode production, which the cli takes over
  //	this. Until 2026-09-12 it did not, so the container served the
  //	development build: unminified, every module wrapped in eval, and
  //	the whole of bootstrap and react in readable source. That is 15 MB
  //	over the wire for a page whose production build is under 2.
  mode: "development",
  //	one entry, one page. app-requirements was the second until 2026-10-07:
  //	the tree it drew lives in components/ChartFeatureTree.js, which
  //	app-maturity uses, so the page had nothing of its own left and nothing
  //	linked to it any more.
  entry: {
	maturity: "./src/app-maturity.js",
  },
  //	the source map of the bundle, dist/maturity.js.map, for the object
  //	code report: tools finds the functions of a bundle in it by their
  //	place in the source. Hidden, so the bundle names no map and a browser
  //	asks for none; the image leaves it out, see the Dockerfile. None was
  //	written until 2026-12-19, and the report of P0511.0 listed no function.
  devtool: "hidden-source-map",
  output: {
    path: path.resolve(__dirname, "dist"), // output folder
//    publicPath: "/",
  },
  module: {
    rules: [
		{
			test: /\.?js$/,
			exclude: /node_modules/,
			use: {
			  loader: "babel-loader",
			  options: {
				presets: ["@babel/preset-env", ["@babel/preset-react", { runtime: "automatic" }]],
			  },
			},
		},
		{
			test: /\.css$/,
			use: [
			  "style-loader",
			  "css-loader", // for styles
			],
		},
		{
			test: /\.(jpe?g|gif|png|svg)$/i,
			use: [
			{
				loader: 'url-loader',
				options: {
					limit: 10000,
					//	anything over the limit is written as a file, and dist is
					//	shared with sources: index.html and the images it shows
					//	live there too. The default name is a bare hash next to
					//	them, which no .gitignore glob can tell from a source -
					//	architecture.png and example_... both start with a hex
					//	character. A folder can be told apart, so output goes in
					//	one, the same way dist/*.js and dist/app-*.html are known
					//	by their shape.
					name: 'assets/[contenthash].[ext]'
				}
			}
			]
		},
    ],
  },
  plugins: [
    //	what the build was made of, for the band and the foot
    //
    //	VIEWER_BUILD comes in as an environment variable and is replaced by a
    //	literal here, so the page carries it without asking anyone. The
    //	Dockerfile takes it as a build arg; an empty one leaves "unknown",
    //	which is what the api answers for an unstamped build too - a number
    //	nobody set is worse than none, see routers/version.go.
    new webpack.DefinePlugin({
      VIEWER_BUILD: JSON.stringify(process.env.VIEWER_BUILD || "unknown"),
    }),
    new HtmlWebPackPlugin({
      hash: true,
      title: 'trace',
	  template: "./src/index.html",
	  chunks: ['maturity'],
	  filename: "./app-trace.html"
    }),
  ],
};