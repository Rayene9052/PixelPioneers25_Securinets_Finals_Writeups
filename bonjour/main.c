#include <stdio.h>
#include <unistd.h>
#include <fcntl.h>
#include <errno.h>

extern void gets(char *str);

void setup(){
    setbuf(stdout, NULL);
    setbuf(stdin, NULL);
    setbuf(stderr, NULL);

}
int main(){

    setup();
    char inp[0x30];
    gets(inp);
    return 1;
}      