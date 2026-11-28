<!--
  Feature 2 · the connection list on the page.

  What it should do:
    - a "Refresh" button that calls Connections() from Go
    - one row per connection: program, remote address, state
    - a message instead of rows if Go returns an error

  Where things are:
    - import { Connections } from '../../wailsjs/go/main/App'
      (Wails writes this file each time `wails dev` runs)
    - to show it, add <ConnectionList /> to App.svelte and import it there

  Feature 3 replaces the button with live updates:
    - import { EventsOn } from '../../wailsjs/runtime/runtime'
    - listen for the "connections" event that your Go goroutine sends
-->
<script lang="ts">
  // TODO(feature 2)
</script>

<p>No connections yet.</p>
