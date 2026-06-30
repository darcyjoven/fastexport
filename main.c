#include "stdio.h"
#include "stdlib.h"
#include "string.h"
#include "_cgo_export.h"

char* expexcelgo(char* prog,char* record,char** page,char** value,int length){
   char* ret = exportexcelbygo(prog,record,page,value,length);
   return ret;
}

char* expexcel(char* prog,char* record,char* page1,char* value1,char* page2,char* value2,char* page3,char* value3){
    // 创建 char** 数组
    char **pages = (char **)malloc(3 * sizeof(char *));
    char **values = (char **)malloc(3 * sizeof(char *));
    if (pages == NULL) {
        fprintf(stderr, "Memory allocation failed\n");
        return NULL;
    }
    if (values == NULL) {
        fprintf(stderr, "Memory allocation failed\n");
        return NULL;
    }
    pages[0] = page1;
    pages[1] = page2;
    pages[2] = page3;
    values[0] = value1;
    values[1] = value2;
    values[2] = value3;
    char* ret = expexcelgo(prog,record,pages,values,3);
    free(pages);
    free(values);
    return ret;
}
char* expexcel1(char* prog,char* record,char* page1,char* value1){
    // 创建 char** 数组
    char **pages = (char **)malloc(1 * sizeof(char *));
    char **values = (char **)malloc(1 * sizeof(char *));
    if (pages == NULL) {
        fprintf(stderr, "Memory allocation failed\n");
        return NULL;
    }
    if (values == NULL) {
        fprintf(stderr, "Memory allocation failed\n");
        return NULL;
    }
    pages[0] = page1;
    values[0] = value1;
    char* ret = expexcelgo(prog,record,pages,values,1);
    free(pages);
    free(values);
    return ret;
}
char* expexcel2(char* prog,char* record,char* page1,char* value1,char* page2,char* value2){
    // 创建 char** 数组
    char **pages = (char **)malloc(2 * sizeof(char *));
    char **values = (char **)malloc(2 * sizeof(char *));
    if (pages == NULL) {
        fprintf(stderr, "Memory allocation failed\n");
        return NULL;
    }
    if (values == NULL) {
        fprintf(stderr, "Memory allocation failed\n");
        return NULL;
    }
    pages[0] = page1;
    pages[1] = page2;
    values[0] = value1;
    values[1] = value2;
    char* ret = expexcelgo(prog,record,pages,values,2);
    free(pages);
    free(values);
    return ret;
}
char* expexcel5(char* prog,char* record,char* page1,char* value1,char* page2,char* value2,char* page3,char* value3,char* page4,char* value4,char* page5,char* value5){
    // 创建 char** 数组
    char **pages = (char **)malloc(5 * sizeof(char *));
    char **values = (char **)malloc(5 * sizeof(char *));
    if (pages == NULL) {
        fprintf(stderr, "Memory allocation failed\n");
        return NULL;
    }
    if (values == NULL) {
        fprintf(stderr, "Memory allocation failed\n");
        return NULL;
    }
    pages[0] = page1;
    pages[1] = page2;
    pages[2] = page3;
    pages[3] = page4;
    pages[4] = page5;
    values[0] = value1;
    values[1] = value2;
    values[2] = value3;
    values[3] = value4;
    values[4] = value5;
    char* ret = expexcelgo(prog,record,pages,values,5);
    free(pages);
    free(values);
    return ret;
}
char* expexcel10(char* prog,char* record,char* page1,char* value1,char* page2,char* value2,char* page3,char* value3,char* page4,char* value4,char* page5,char* value5,char* page6,char* value6,char* page7,char* value7,char* page8,char* value8,char* page9,char* value9,char* page10,char* value10){
    // 创建 char** 数组
    char **pages = (char **)malloc(10 * sizeof(char *));
    char **values = (char **)malloc(10 * sizeof(char *));
    if (pages == NULL) {
        fprintf(stderr, "Memory allocation failed\n");
        return NULL;
    }
    if (values == NULL) {
        fprintf(stderr, "Memory allocation failed\n");
        return NULL;
    }
    pages[0] = page1;
    pages[1] = page2;
    pages[2] = page3;
    pages[3] = page4;
    pages[4] = page5;
    pages[5] = page6;
    pages[6] = page7;
    pages[7] = page8;
    pages[8] = page9;
    pages[9] = page10;
    values[0] = value1;
    values[1] = value2;
    values[2] = value3;
    values[3] = value4;
    values[4] = value5;
    values[5] = value6;
    values[6] = value7;
    values[7] = value8;
    values[8] = value9;
    values[9] = value10;
    char* ret = expexcelgo(prog,record,pages,values,10);
    free(pages);
    free(values);
    return ret;
}



char* expexcel32(char* prog,char* record,
                 char* page1,char* value1,char* page2,char* value2,char* page3,char* value3,char* page4,char* value4,char* page5,char* value5,
                 char* page6,char* value6,char* page7,char* value7,char* page8,char* value8,char* page9,char* value9,char* page10,char* value10,
                 char* page11,char* value11,char* page12,char* value12,char* page13,char* value13,char* page14,char* value14,char* page15,char* value15,
                 char* page16,char* value16,char* page17,char* value17,char* page18,char* value18,char* page19,char* value19,char* page20,char* value20,
                 char* page21,char* value21,char* page22,char* value22,char* page23,char* value23,char* page24,char* value24,char* page25,char* value25,
                 char* page26,char* value26,char* page27,char* value27,char* page28,char* value28,char* page29,char* value29,char* page30,char* value30,
                 char* page31,char* value31,char* page32,char* value32){
    // 创建 char** 数组
    char **pages = (char **)malloc(32 * sizeof(char *));
    char **values = (char **)malloc(32 * sizeof(char *));
    if (pages == NULL) {
        fprintf(stderr, "Memory allocation failed\n");
        return NULL;
    }
    if (values == NULL) {
        fprintf(stderr, "Memory allocation failed\n");
        return NULL;
    }
    pages[0] = page1;
    pages[1] = page2;
    pages[2] = page3;
    pages[3] = page4;
    pages[4] = page5;
    pages[5] = page6;
    pages[6] = page7;
    pages[7] = page8;
    pages[8] = page9;
    pages[9] = page10;
    pages[10] = page11;
    pages[11] = page12;
    pages[12] = page13;
    pages[13] = page14;
    pages[14] = page16;
    pages[15] = page16;
    pages[16] = page17;
    pages[17] = page18;
    pages[18] = page19;
    pages[19] = page20;
    pages[20] = page21;
    pages[21] = page22;
    pages[22] = page23;
    pages[23] = page24;
    pages[24] = page25;
    pages[25] = page26;
    pages[26] = page27;
    pages[27] = page28;
    pages[28] = page29;
    pages[29] = page30;
    pages[30] = page31;
    pages[31] = page32;
    values[0] = value1;
    values[1] = value3;
    values[2] = value3;
    values[3] = value4;
    values[4] = value5;
    values[5] = value6;
    values[6] = value7;
    values[7] = value8;
    values[8] = value9;
    values[9] = value10;
    values[10] = value11;
    values[11] = value12;
    values[12] = value13;
    values[13] = value14;
    values[14] = value16;
    values[15] = value16;
    values[16] = value17;
    values[17] = value18;
    values[18] = value19;
    values[19] = value20;
    values[20] = value21;
    values[21] = value22;
    values[22] = value23;
    values[23] = value24;
    values[24] = value25;
    values[25] = value26;
    values[26] = value27;
    values[27] = value28;
    values[28] = value29;
    values[29] = value30;
    values[30] = value31;
    values[31] = value32;
    char* ret = expexcelgo(prog,record,pages,values,32);
    free(pages);
    free(values);
    return ret;
}