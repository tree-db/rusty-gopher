#include <stdio.h>
#include <unistd.h>
int main(int argc,char **argv) {
  char *ordinary[]={"ZZ=last","BAR=x=y","FOO=old","\xff=raw","EMPTY=",NULL};
  char *raw[]={"ZZ=last","BAR=first","BARE","FOO=old","BAR=dup","=raw","=x=y","","\xff=raw","EMPTY=",NULL};
  char *bare[]={"FOO","ZZ=last","BAR=","EMPTY=",NULL};
  char *none[]={NULL};
  char **profiles[]={ordinary,raw,bare,none};
  if(argc!=3||argv[1][0]<'0'||argv[1][0]>'3'||argv[1][1]!='\0')return 64;
  char *args[]={argv[2],NULL};
  execve(args[0],args,profiles[argv[1][0]-'0']);
  perror("execve");return 125;
}
