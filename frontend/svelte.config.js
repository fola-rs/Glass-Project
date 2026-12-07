// Svelte's own settings. The preprocessor lets .svelte files use
// <script lang="ts"> (TypeScript) instead of only plain JavaScript.
import sveltePreprocess from 'svelte-preprocess'

export default {
  // Consult https://github.com/sveltejs/svelte-preprocess
  // for more information about preprocessors
  preprocess: sveltePreprocess()
}
