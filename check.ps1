# 这个命令会逐行扫描，如果发现非法字符，会打印出行号和内容
$path = "apmq002_17094530492_value_s_pmk_1.xml"
$n = 1
Get-Content $path -ReadCount 1000 | ForEach-Object {
    foreach ($line in $_) {
        if ($line -match '[\x00-\x08\x0B\x0C\x0E-\x1F]') {
            Write-Host "在第 $n 行发现特殊符号！"
            Write-Host "内容摘要: $($line.Substring(0, [Math]::Min(20, $line.Length)))"
        }
        $n++
    }
}