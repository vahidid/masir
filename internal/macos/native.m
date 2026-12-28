#import <Cocoa/Cocoa.h>
#import <ServiceManagement/ServiceManagement.h>
#import <WebKit/WebKit.h>
#include "native.h"

void *masir_icon_png(const char *path, int size, int *length) {
	@autoreleasepool {
		NSImage *icon = [[NSWorkspace sharedWorkspace] iconForFile:[[NSString stringWithUTF8String:path] stringByResolvingSymlinksInPath]];
		if (!icon) return NULL;
		NSBitmapImageRep *bitmap = [[[NSBitmapImageRep alloc] initWithBitmapDataPlanes:NULL
			pixelsWide:size pixelsHigh:size bitsPerSample:8 samplesPerPixel:4 hasAlpha:YES isPlanar:NO
			colorSpaceName:NSCalibratedRGBColorSpace bytesPerRow:0 bitsPerPixel:0] autorelease];
		[NSGraphicsContext saveGraphicsState];
		[NSGraphicsContext setCurrentContext:[NSGraphicsContext graphicsContextWithBitmapImageRep:bitmap]];
		[icon drawInRect:NSMakeRect(0, 0, size, size) fromRect:NSZeroRect operation:NSCompositingOperationCopy fraction:1];
		[NSGraphicsContext restoreGraphicsState];
		NSData *png = [bitmap representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
		*length = (int)png.length;
		void *copy = malloc(png.length);
		memcpy(copy, png.bytes, png.length);
		return copy;
	}
}

char *masir_display_name(const char *path) {
	@autoreleasepool {
		NSString *name = [[NSFileManager defaultManager] displayNameAtPath:[NSString stringWithUTF8String:path]];
		return strdup(name.UTF8String);
	}
}

int masir_login_item(int change) {
	SMAppService *service = [SMAppService mainAppService];
	NSError *error = nil;
	if (change == 1) [service registerAndReturnError:&error];
	if (change == 0) [service unregisterAndReturnError:&error];
	return error ? -1 : service.status == SMAppServiceStatusEnabled;
}

// A small window for company sign-in pages. The VPN needs a cookie from the
// last page, and a normal browser does not give cookies to other apps.
@interface MasirSignIn : NSObject <WKNavigationDelegate, WKUIDelegate, NSWindowDelegate>
@property(retain) NSWindow *window;
@property(retain) WKWebView *view;
@property(copy) NSString *finalURL;
@property(copy) NSArray<NSString *> *names;
@property(copy) NSArray<NSString *> *early;
@property uintptr_t handle;
@property BOOL done;
@end

@implementation MasirSignIn

- (void)finish:(NSString *)url cookies:(NSDictionary *)cookies {
	if (self.done) return;
	self.done = YES;
	NSData *json = [NSJSONSerialization dataWithJSONObject:@{@"finalUrl" : url ?: @"", @"cookies" : cookies ?: @{}} options:0 error:nil];
	NSString *text = [[[NSString alloc] initWithData:json encoding:NSUTF8StringEncoding] autorelease];
	masirSignInDone(self.handle, (char *)text.UTF8String);
	self.view.navigationDelegate = nil;
	self.window.delegate = nil;
	[self.window close];
	[self autorelease];
}

- (void)check {
	if (self.done) return;
	NSString *host = self.view.URL.host;
	BOOL atEnd = [self.view.URL.absoluteString hasPrefix:self.finalURL];
	[self.view.configuration.websiteDataStore.httpCookieStore getAllCookies:^(NSArray<NSHTTPCookie *> *all) {
		NSMutableDictionary *found = [NSMutableDictionary dictionary];
		for (NSHTTPCookie *cookie in all) {
			NSString *domain = [cookie.domain hasPrefix:@"."] ? [cookie.domain substringFromIndex:1] : cookie.domain;
			if (!host || !([host isEqualToString:domain] || [host hasSuffix:[@"." stringByAppendingString:domain]])) continue;
			if (cookie.value.length == 0) continue;
			if ([self.early containsObject:cookie.name]) {
				[self finish:@"" cookies:@{cookie.name : cookie.value}];
				return;
			}
			if ([self.names containsObject:cookie.name]) found[cookie.name] = cookie.value;
		}
		if (atEnd && found.count > 0) [self finish:self.finalURL cookies:found];
	}];
}

- (void)webView:(WKWebView *)view didFinishNavigation:(WKNavigation *)navigation {
	[self check];
}

- (WKWebView *)webView:(WKWebView *)view createWebViewWithConfiguration:(WKWebViewConfiguration *)configuration
	forNavigationAction:(WKNavigationAction *)action windowFeatures:(WKWindowFeatures *)features {
	if (!action.targetFrame) [view loadRequest:action.request]; // keep pop-ups in this window
	return nil;
}

- (void)windowWillClose:(NSNotification *)notification {
	[self finish:@"" cookies:@{}];
}

- (void)dealloc {
	[_window release]; [_view release]; [_finalURL release]; [_names release]; [_early release];
	[super dealloc];
}
@end

void masir_sign_in(const char *json, const char *title, uintptr_t handle) {
	NSDictionary *request = [NSJSONSerialization JSONObjectWithData:[NSData dataWithBytes:json length:strlen(json)] options:0 error:nil];
	NSString *windowTitle = [NSString stringWithUTF8String:title];
	dispatch_async(dispatch_get_main_queue(), ^{
		MasirSignIn *signIn = [[MasirSignIn alloc] init];
		signIn.handle = handle;
		signIn.finalURL = request[@"finalUrl"] ?: @"";
		signIn.names = request[@"cookies"] ?: @[];
		signIn.early = request[@"earlyCookies"] ?: @[];
		WKWebViewConfiguration *configuration = [[[WKWebViewConfiguration alloc] init] autorelease];
		configuration.websiteDataStore = [WKWebsiteDataStore nonPersistentDataStore];
		signIn.view = [[[WKWebView alloc] initWithFrame:NSMakeRect(0, 0, 480, 640) configuration:configuration] autorelease];
		signIn.view.navigationDelegate = signIn;
		signIn.view.UIDelegate = signIn;
		signIn.window = [[[NSWindow alloc] initWithContentRect:NSMakeRect(0, 0, 480, 640)
			styleMask:NSWindowStyleMaskTitled | NSWindowStyleMaskClosable | NSWindowStyleMaskResizable
			backing:NSBackingStoreBuffered defer:NO] autorelease];
		signIn.window.releasedWhenClosed = NO;
		signIn.window.title = windowTitle;
		signIn.window.contentView = signIn.view;
		signIn.window.delegate = signIn;
		[signIn.window center];
		[signIn.window makeKeyAndOrderFront:nil];
		[NSApp activateIgnoringOtherApps:YES];
		[signIn.view loadRequest:[NSURLRequest requestWithURL:[NSURL URLWithString:request[@"url"]]]];
	});
}
