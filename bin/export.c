#include <stdio.h>
#include <string.h>
#include <stdlib.h>
#include <assert.h>
#include <limits.h>
#include "f2c/fglExt.h"

#define SZ 5000

char* expexcel(char* prog,char* record,char* page1,char* value1,char* page2,char* value2,char* page3,char* value3);
char* expexcel1(char* prog,char* record,char* page1,char* value1);
char* expexcel2(char* prog,char* record,char* page1,char* value1,char* page2,char* value2);
char* expexcel5(char* prog,char* record,char* page1,char* value1,char* page2,char* value2,char* page3,char* value3,char* page4,char* value4,char* page5,char* value5);
char* expexcel10(char* prog,char* record,char* page1,char* value1,char* page2,char* value2,char* page3,char* value3,char* page4,char* value4,char* page5,char* value5,
                char* page6,char* value6,char* page7,char* value7,char* page8,char* value8,char* page9,char* value9,char* page10,char* value10);
char* expexcel32(char* prog,char* record,
                 char* page1,char* value1,char* page2,char* value2,char* page3,char* value3,char* page4,char* value4,char* page5,char* value5,
                 char* page6,char* value6,char* page7,char* value7,char* page8,char* value8,char* page9,char* value9,char* page10,char* value10,
                 char* page11,char* value11,char* page12,char* value12,char* page13,char* value13,char* page14,char* value14,char* page15,char* value15,
                 char* page16,char* value16,char* page17,char* value17,char* page18,char* value18,char* page19,char* value19,char* page20,char* value20,
                 char* page21,char* value21,char* page22,char* value22,char* page23,char* value23,char* page24,char* value24,char* page25,char* value25,
                 char* page26,char* value26,char* page27,char* value27,char* page28,char* value28,char* page29,char* value29,char* page30,char* value30,
                 char* page31,char* value31,char* page32,char* value32);

int exportexcel(int in_num){
    assert(in_num==8);
    char prog[SZ],record[SZ];
    char page1[SZ],page2[SZ],page3[SZ];
    char value1[SZ],value2[SZ],value3[SZ];

    popvchar(value3,SZ);
    popvchar(page3,SZ);
    popvchar(value2,SZ);
    popvchar(page2,SZ);
    popvchar(value1,SZ);
    popvchar(page1,SZ);
    popvchar(record,SZ);
    popvchar(prog,SZ);

    char* file = expexcel(prog,record,page1,value1,page2,value2,page3,value3);
    pushvchar(file,strlen(file));

    return 1;
}
int exportexcel1(int in_num){
    assert(in_num==4);
    char prog[SZ],record[SZ];
    char page1[SZ];
    char value1[SZ];


    popvchar(value1,SZ);
    popvchar(page1,SZ);
    popvchar(record,SZ);
    popvchar(prog,SZ);

    char* file = expexcel1(prog,record,page1,value1);
    pushvchar(file,strlen(file));
    return 1;
}
int exportexcel2(int in_num){
    assert(in_num==6);
    char prog[SZ],record[SZ];
    char page1[SZ],page2[SZ];
    char value1[SZ],value2[SZ];

    popvchar(value2,SZ);
    popvchar(value1,SZ);
    popvchar(page2,SZ);
    popvchar(page1,SZ);
    popvchar(record,SZ);
    popvchar(prog,SZ);

    char* file = expexcel2(prog,record,page1,page2,value1,value2);
    pushvchar(file,strlen(file));
    return 1;
}
int exportexcel5(int in_num){
    assert(in_num==12);
    char prog[SZ],record[SZ];
    char page1[SZ],page2[SZ],page3[SZ],page4[SZ],page5[SZ];
    char value1[SZ],value2[SZ],value3[SZ],value4[SZ],value5[SZ];

    popvchar(value5,SZ);
    popvchar(page5,SZ);
    popvchar(value4,SZ);
    popvchar(page4,SZ);
    popvchar(value3,SZ);
    popvchar(page3,SZ);
    popvchar(value2,SZ);
    popvchar(page2,SZ);
    popvchar(value1,SZ);
    popvchar(page1,SZ);
    popvchar(record,SZ);
    popvchar(prog,SZ);

    char* file = expexcel5(prog,record,page1,value1,page2,value2,page3,value3,page4,value4,page5,value5);
    pushvchar(file,strlen(file));
    return 1;
}
int exportexcel10(int in_num){
    assert(in_num==22);
    char prog[SZ],record[SZ];
    char page1[SZ],page2[SZ],page3[SZ],page4[SZ],page5[SZ],page6[SZ],page7[SZ],page8[SZ],page9[SZ],page10[SZ];
    char value1[SZ],value2[SZ],value3[SZ],value4[SZ],value5[SZ],value6[SZ],value7[SZ],value8[SZ],value9[SZ],value10[SZ];

    popvchar(value10,SZ);
    popvchar(page10,SZ);
    popvchar(value9,SZ);
    popvchar(page9,SZ);
    popvchar(value8,SZ);
    popvchar(page8,SZ);
    popvchar(value7,SZ);
    popvchar(page7,SZ);
    popvchar(value6,SZ);
    popvchar(page6,SZ);
    popvchar(value5,SZ);
    popvchar(page5,SZ);
    popvchar(value4,SZ);
    popvchar(page4,SZ);
    popvchar(value3,SZ);
    popvchar(page3,SZ);
    popvchar(value2,SZ);
    popvchar(page2,SZ);
    popvchar(value1,SZ);
    popvchar(page1,SZ);
    popvchar(record,SZ);
    popvchar(prog,SZ);

    char* file = expexcel10(prog,record,page1,value1,page2,value2,page3,value3,page4,value4,page5,value5,page6,value6,page7,value7,page8,value8,page9,value9,page10,value10);
    pushvchar(file,strlen(file));
    return 1;
}

int exportexcel32(int in_num){
    assert(in_num==66);
    char prog[SZ],record[SZ];
    char page1[SZ],page2[SZ],page3[SZ],page4[SZ],page5[SZ],page6[SZ],page7[SZ],page8[SZ],page9[SZ],page10[SZ];
    char page11[SZ],page12[SZ],page13[SZ],page14[SZ],page15[SZ],page16[SZ],page17[SZ],page18[SZ],page19[SZ],page20[SZ];
    char page21[SZ],page22[SZ],page23[SZ],page24[SZ],page25[SZ],page26[SZ],page27[SZ],page28[SZ],page29[SZ],page30[SZ];
    char page31[SZ],page32[SZ];
    char value1[SZ],value2[SZ],value3[SZ],value4[SZ],value5[SZ],value6[SZ],value7[SZ],value8[SZ],value9[SZ],value10[SZ];
    char value11[SZ],value12[SZ],value13[SZ],value14[SZ],value15[SZ],value16[SZ],value17[SZ],value18[SZ],value19[SZ],value20[SZ];
    char value21[SZ],value22[SZ],value23[SZ],value24[SZ],value25[SZ],value26[SZ],value27[SZ],value28[SZ],value29[SZ],value30[SZ];
    char value31[SZ],value32[SZ];

    popvchar(value32,SZ);
    popvchar(page32,SZ);
    popvchar(value31,SZ);
    popvchar(page31,SZ);

    popvchar(value30,SZ);
    popvchar(page30,SZ);
    popvchar(value29,SZ);
    popvchar(page29,SZ);
    popvchar(value28,SZ);
    popvchar(page28,SZ);
    popvchar(value27,SZ);
    popvchar(page27,SZ);
    popvchar(value26,SZ);
    popvchar(page26,SZ);
    popvchar(value25,SZ);
    popvchar(page25,SZ);
    popvchar(value24,SZ);
    popvchar(page24,SZ);
    popvchar(value23,SZ);
    popvchar(page23,SZ);
    popvchar(value22,SZ);
    popvchar(page22,SZ);
    popvchar(value21,SZ);
    popvchar(page21,SZ);

    popvchar(value20,SZ);
    popvchar(page20,SZ);
    popvchar(value19,SZ);
    popvchar(page19,SZ);
    popvchar(value18,SZ);
    popvchar(page18,SZ);
    popvchar(value17,SZ);
    popvchar(page17,SZ);
    popvchar(value16,SZ);
    popvchar(page16,SZ);
    popvchar(value15,SZ);
    popvchar(page15,SZ);
    popvchar(value14,SZ);
    popvchar(page14,SZ);
    popvchar(value13,SZ);
    popvchar(page13,SZ);
    popvchar(value12,SZ);
    popvchar(page12,SZ);
    popvchar(value11,SZ);
    popvchar(page11,SZ);

    popvchar(value10,SZ);
    popvchar(page10,SZ);
    popvchar(value9,SZ);
    popvchar(page9,SZ);
    popvchar(value8,SZ);
    popvchar(page8,SZ);
    popvchar(value7,SZ);
    popvchar(page7,SZ);
    popvchar(value6,SZ);
    popvchar(page6,SZ);
    popvchar(value5,SZ);
    popvchar(page5,SZ);
    popvchar(value4,SZ);
    popvchar(page4,SZ);
    popvchar(value3,SZ);
    popvchar(page3,SZ);
    popvchar(value2,SZ);
    popvchar(page2,SZ);
    popvchar(value1,SZ);
    popvchar(page1,SZ);
    popvchar(record,SZ);
    popvchar(prog,SZ);

    char* file = expexcel32(prog,record,
                            page1,value1,page2,value2,page3,value3,page4,value4,page5,value5,page6,value6,page7,value7,page8,value8,page9,value9,page10,value10,
                            page11,value11,page12,value12,page13,value13,page14,value14,page15,value15,page16,value16,page17,value17,page18,value18,page19,value19,page20,value20,
                            page21,value21,page22,value22,page23,value23,page24,value24,page25,value25,page26,value26,page27,value27,page28,value28,page29,value29,page30,value30,
                            page31,value31,page32,value32);
    pushvchar(file,strlen(file));
    return 1;
}

int main(){
    char *prog,*record,*page1,*value1;
    prog="p_admin_wo";
    record="/u1/topprod/tiptop/extend/go/code/export/temp/p_admin_wo61854c6119d2-efb2-4de9-965d-729b374c30b0.xml";
    page1="s_sfb";
    value1="/u1/topprod/tiptop/extend/go/code/export/temp/p_admin_wo61852491a64f-7c6b-4346-8aee-ffd18e965c3e.xml";
    char* file = expexcel1(prog,record,page1,value1);
    return 0;
}

UsrFunction usrFunctions[]={
  { "exportexcel", exportexcel, 8, 1 },
  { "exportexcel1", exportexcel1, 4, 1 },
  { "exportexcel2", exportexcel2, 6, 1 },
  { "exportexcel5", exportexcel5, 12, 1 },
  { "exportexcel10", exportexcel10, 22, 1 },
  { "exportexcel32", exportexcel10, 66, 1 },
  { 0,0,0,0 }
};