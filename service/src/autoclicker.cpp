/*
#include <X11/Xlib.h>
#include<stdio.h>
#include<unistd.h>
#include <stdlib.h>
#include <string.h>

#include <unistd.h>

#include <X11/Xlib.h>
#include <X11/Xutil.h>

void mouseClick(Display* display, Window* window, int button)
{
    XEvent event;
    memset(&event, 0x00, sizeof(event));

    event.type = ButtonPress;
    event.xbutton.button = button;
    event.xbutton.same_screen = True;

    XQueryPointer(display, *window, &event.xbutton.root, &event.xbutton.window, &event.xbutton.x_root, &event.xbutton.y_root, &event.xbutton.x, &event.xbutton.y, &event.xbutton.state);

    event.xbutton.subwindow = event.xbutton.window;

    while(event.xbutton.subwindow)
    {
        event.xbutton.window = event.xbutton.subwindow;

        XQueryPointer(display, event.xbutton.window, &event.xbutton.root, &event.xbutton.subwindow, &event.xbutton.x_root, &event.xbutton.y_root, &event.xbutton.x, &event.xbutton.y, &event.xbutton.state);
    }

    if(XSendEvent(display, PointerWindow, True, 0xfff, &event) == 0) fprintf(stderr, "Error\n");

    XFlush(display);

    usleep(100000);

    event.type = ButtonRelease;
    event.xbutton.state = 0x100;

    if(XSendEvent(display, PointerWindow, True, 0xfff, &event) == 0) fprintf(stderr, "Error\n");

    XFlush(display);
}

int move_mouse(Display* display, Window* root, int x, int y) {

    XWarpPointer(display, None, *root, 0, 0, 0, 0, x, y);
}

int main(int argc,char * argv[]) {
    Display* display = XOpenDisplay(NULL);
    Window root = DefaultRootWindow(display);
    int x, y, amount_times, which_one;

    if (display == NULL)
    {
        fprintf(stderr, "Error, display is closed...\n");
        exit(EXIT_FAILURE);
    }

    printf("Welcome to the auto-clicker console!\n\n");

    printf("Enter the coordinates you would like the clicking to be (x, y): ");
    scanf("%d %d", &x, &y);

    printf("Enter the amount of clicks to perform: ");
    scanf("%d", &amount_times);

    printf("Enter which key to press (1 for left, 2 for right): ");
    scanf("%d", &which_one);

    printf("Moving mouse to %d %d\n", x, y);
    move_mouse(display, &root, x, y);
    
    for (int i = 0; i < amount_times; i++) 
    {
        if (which_one == 1)
        {
            printf("clicking button1\n");
            mouseClick(display, &root, Button1);
        }
        else if (which_one == 2)
        {
            printf("clicking button3\n");
            mouseClick(display, &root, Button3);
        }
    }

    XFlush(display);
    XCloseDisplay(display);

    return 0;
}
*/