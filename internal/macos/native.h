#include <stdint.h>

void *masir_icon_png(const char *path, int size, int *length);
char *masir_display_name(const char *path);
int masir_login_item(int change); // 1 on, 0 off, -1 read
void masir_sign_in(const char *json, const char *title, uintptr_t handle);
extern void masirSignInDone(uintptr_t handle, char *json);
