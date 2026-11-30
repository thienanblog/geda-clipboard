#ifndef GEDA_SAVEFILE_DARWIN_H
#define GEDA_SAVEFILE_DARWIN_H

// Shows a modal save panel. Returns 1 and sets *outPath (caller frees) when the
// user chose a location, 0 when they cancelled.
int gedaChooseSavePath(const char *title, const char *defaultName, const char *ext, char **outPath);

// Selects the file in Finder.
void gedaRevealPath(const char *path);

// Returns a base64 security-scoped bookmark for a folder (caller frees), or
// NULL with *errorMessage set (caller frees).
char *gedaFolderBookmark(const char *path, char **errorMessage);

#endif
