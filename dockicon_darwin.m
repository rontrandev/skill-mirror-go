#import <AppKit/AppKit.h>

void setDockIcon(const void *bytes, long length) {
    NSData *data = [NSData dataWithBytes:bytes length:(NSUInteger)length];
    dispatch_async(dispatch_get_main_queue(), ^{
        NSImage *image = [[NSImage alloc] initWithData:data];
        if (image != nil) {
            [NSApp setApplicationIconImage:image];
            [image release];
        }
    });
}
