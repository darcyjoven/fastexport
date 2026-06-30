#include "f2c/fglExt.h"

int exportexcel(int in_num);
int exportexcel1(int in_num);
int exportexcel2(int in_num);
int exportexcel5(int in_num);
int exportexcel10(int in_num);
int exportexcel32(int in_num);

UsrFunction usrFunctions[]={
  { "exportexcel", exportexcel, 8, 1 },
  { "exportexcel1", exportexcel1, 4, 1 },
  { "exportexcel2", exportexcel2, 6, 1 },
  { "exportexcel5", exportexcel5, 12, 1 },
  { "exportexcel10", exportexcel10, 22, 1 },
  { "exportexcel32", exportexcel10, 66, 1 },
  { 0,0,0,0 }
};
