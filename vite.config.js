import tailwindcss from '@tailwindcss/vite'
import laravel from 'laravel-vite-plugin'
import { defineConfig } from 'vite'

export default defineConfig({
	plugins: [
		laravel({
			input: ['resources/css/app.css', 'resources/js/app.js', 'resources/js/count.js'],
			refresh: false,
			detectTls: false,
		}),
		tailwindcss(),
	],
	build: {
		rollupOptions: {
			output: {
				// The tracked sites embed /count.js, which serves this file, so its
				// name has no hash.
				entryFileNames: (chunk) => chunk.name === 'count'
					? '[name].js'
					: 'assets/[name]-[hash].js',
			},
		},
	},
	server: {
		host: 'localhost',
		watch: { ignored: ['**/storage/**'] },
	},
})
