#import <Cocoa/Cocoa.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>
#include <stdlib.h>
#include <string.h>
#include "savefile_darwin.h"

static char *copyCString(NSString *s) {
    if (s == nil) {
        return NULL;
    }
    const char *utf8 = [s UTF8String];
    if (utf8 == NULL) {
        return NULL;
    }
    return strdup(utf8);
}

// AppKit panels must run on the main thread, while Go calls arrive on whatever
// thread the goroutine happens to occupy.
static void onMain(dispatch_block_t block) {
    if ([NSThread isMainThread]) {
        block();
    } else {
        dispatch_sync(dispatch_get_main_queue(), block);
    }
}

int gedaChooseSavePath(const char *title, const char *defaultName, const char *ext, char **outPath) {
    __block int chosen = 0;
    NSString *titleString = [NSString stringWithUTF8String:title];
    NSString *nameString = [NSString stringWithUTF8String:defaultName];
    NSString *extString = [NSString stringWithUTF8String:ext];
    onMain(^{
        @autoreleasepool {
            // Geda runs as a menu bar accessory with its popup already hidden,
            // so without activating, the panel opens behind the app the user
            // was in and looks as if nothing happened.
            if (@available(macOS 14.0, *)) {
                [NSApp activate];
            } else {
                [NSApp activateIgnoringOtherApps:YES];
            }
            NSSavePanel *panel = [NSSavePanel savePanel];
            panel.title = titleString;
            panel.nameFieldStringValue = nameString;
            panel.canCreateDirectories = YES;
            // The app requires macOS 13, but cgo compiles against an older
            // deployment target, so the check keeps the build free of
            // availability warnings rather than guarding a real code path.
            if (@available(macOS 11.0, *)) {
                UTType *type = [UTType typeWithFilenameExtension:extString];
                if (type != nil) {
                    panel.allowedContentTypes = @[ type ];
                }
            }
            // A standalone modal window rather than a sheet: the popup window
            // it would attach to is hidden while the panel is open.
            [panel setLevel:NSModalPanelWindowLevel];
            if ([panel runModal] == NSModalResponseOK && panel.URL != nil) {
                *outPath = copyCString(panel.URL.path);
                chosen = *outPath != NULL;
            }
        }
    });
    return chosen;
}

void gedaRevealPath(const char *path) {
    NSString *pathString = [NSString stringWithUTF8String:path];
    // Synchronous, so a caller holding sandbox access to the folder keeps it
    // until the request has been handed to Finder.
    onMain(^{
        @autoreleasepool {
            NSURL *url = [NSURL fileURLWithPath:pathString];
            [[NSWorkspace sharedWorkspace] activateFileViewerSelectingURLs:@[ url ]];
        }
    });
}

char *gedaFolderBookmark(const char *path, char **errorMessage) {
    @autoreleasepool {
        NSURL *url = [NSURL fileURLWithPath:[NSString stringWithUTF8String:path] isDirectory:YES];
        NSError *error = nil;
        NSData *data = [url bookmarkDataWithOptions:NSURLBookmarkCreationWithSecurityScope
                     includingResourceValuesForKeys:nil
                                      relativeToURL:nil
                                              error:&error];
        if (data == nil) {
            *errorMessage = copyCString(error != nil ? error.localizedDescription : @"create folder bookmark");
            return NULL;
        }
        return copyCString([data base64EncodedStringWithOptions:0]);
    }
}
