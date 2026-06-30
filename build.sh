echo "1. go 程序编译"
cd $CGO/code/export && golang build -buildmode=c-shared -o $CGO/out/libexpgo.so
echo "2. link -s 链接go.so 到 $FGLDIR/lib"
rm -f $FGLDIR/lib/libexpgo.so && ln -s /u1/topprod/topcust/cgo/out/libexpgo.so $FGLDIR/lib/libexpgo.so
echo "3. gcc 编译c文件"
gcc -c -I$FGLDIR/include -I$CGO/out -fPIC -o $CGO/code/export/bin/export.o $CGO/code/export/bin/export.c
echo "4. gcc 链接o文件"
gcc -shared -o $CGO/out/libexport.so $CGO/code/export/bin/export.o  -L $FGLDIR/lib -lfgl -lexpgo
echo "5. link -s 链接so文件到目的目录"
rm -f $CGO/42m/libexport.so && ln -s /u1/topprod/topcust/cgo/out/libexport.so $CGO/42m/libexport.so