package gitvm

// ASCII icons shared by every TUI view. They echo the arrows and nodes of the
// startup banner (the cat's commit-graph tail) and must keep their meaning without colour, so each one is a
// distinct printable-ASCII glyph (bytes 0x20-0x7E).
const (
	iconCursor  = "--> " // focused row
	iconPad     = "    " // unfocused row and detail indent; same width as iconCursor
	iconActive  = "(*)"  // profile currently active
	iconDanger  = "(!)"  // destructive action or warning
	iconField   = "::"   // create-form field
	iconCaret   = "_"    // insertion point of the focused form field
	iconConfirm = "(?)"  // confirmation prompt
	iconStatus  = "(i)"  // informational status message
	iconError   = "(x)"  // error message
)

// icons lists every icon so tests can verify the whole set.
var icons = []string{iconCursor, iconPad, iconActive, iconDanger, iconField, iconCaret, iconConfirm, iconStatus, iconError}

// banner is the original GitVM mascot shown on the action menu: a cat whose
// tail turns into a commit graph. It is deliberately not GitHub's Octocat.
const banner = `    /\_/\
   ( o.o )    GitVM
    > ^ <     Git profile manager
   /|   |\
  (_|   |_)__o--o--o`
