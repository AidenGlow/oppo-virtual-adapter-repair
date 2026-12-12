# Executed by Windows PowerShell with -NoProfile. Inputs are data, never script text.
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$request = ConvertFrom-Json -InputObject $env:OPPO_FORWARD_REQUEST
$store = [Microsoft.Win32.Registry]::LocalMachine
$path = 'SOFTWARE\AidenGlow.OppoAdapterRepair.IPv4'
$records = $null
$mutex = $null
$locked = $false

function Get-ForwardAdapters {
    $rows = @(Get-NetIPInterface -AddressFamily IPv4 -PolicyStore ActiveStore)
    foreach ($adapter in Get-NetAdapter -Physical) {
        if ($adapter.HardwareInterface -ne $true -or $adapter.Virtual -eq $true) { continue }
        $id = ([guid]$adapter.InterfaceGuid).ToString('D')
        if ($id -eq [guid]::Empty.ToString()) { continue }
        $matchesIP = @($rows | Where-Object { $_.InterfaceIndex -eq $adapter.ifIndex -and $_.InterfaceAlias -eq $adapter.Name })
        if ($matchesIP.Count -ne 1) { continue }
        $state = [string]$matchesIP[0].Forwarding
        if ($state -notin 'Enabled','Disabled') { continue }
        $saved = ''
        if ($null -ne $records) { $saved = [string]$records.GetValue($id, '') }
        $up = [string]$adapter.Status -eq 'Up'
        if (-not $up -and -not $saved) { continue }
        [pscustomobject]@{
            ID = $id
            Index = [int]$adapter.ifIndex
            Name = [string]$adapter.Name
            Description = [string]$adapter.InterfaceDescription
            Up = $up
            State = $state
            Record = $saved
        }
    }
}

function Get-SelectedAdapter {
    $rows = @(Get-ForwardAdapters | Where-Object { $_.ID -eq $request.ID })
    if ($rows.Count -ne 1 -or $rows[0].Index -ne $request.Index -or $rows[0].Name -cne $request.Name) {
        throw '网卡已变化，请重新检测并选择。'
    }
    return $rows[0]
}

try {
    if ($request.Action -eq 'detect') {
        $records = $store.OpenSubKey($path)
        $result = @(Get-ForwardAdapters)
    } else {
        if ($request.Action -notin 'disable','restore') { throw '未知的操作。' }
        $mutex = [Threading.Mutex]::new($false, 'Global\AidenGlow.OppoAdapterRepair.IPv4')
        try { $locked = $mutex.WaitOne(0) } catch [Threading.AbandonedMutexException] { $locked = $true }
        if (-not $locked) { throw '另一窗口正在操作，请稍后重新检测。' }

        # A volatile HKLM key survives application restarts, but not a Windows reboot.
        $records = $store.OpenSubKey($path, $true)
        $card = Get-SelectedAdapter
        if ($card.State -ne $request.State -or $card.Record -cne $request.Record) {
            throw '转发状态或恢复记录已变化，请重新检测。'
        }
        if ($request.Action -eq 'disable') {
            if (-not $card.Up -or $card.State -ne 'Enabled') { throw '只能临时关闭已连接且开启转发的网卡。' }
            if ($null -eq $records) {
                $records = $store.CreateSubKey($path, $true, [Microsoft.Win32.RegistryOptions]::Volatile)
            }
            $target = 'Disabled'
            # Only enabled interfaces are changed. Never fabricate a restore for an originally disabled one.
            $stamp = 'Enabled:' + [guid]::NewGuid().ToString('D')
            $records.SetValue($card.ID, $stamp)
            if ($records.GetValue($card.ID) -cne $stamp) { throw '未能保存原始转发状态，已取消。' }
        } else {
            if ($card.State -ne 'Disabled' -or $card.Record -cnotmatch '^Enabled:[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$') {
                throw '没有匹配的恢复记录，请重新检测。'
            }
            $target = 'Enabled'
        }
        try {
            Set-NetIPInterface -InterfaceIndex $card.Index -AddressFamily IPv4 -PolicyStore ActiveStore -Forwarding $target -Confirm:$false
        } catch {
            # A provider error may happen after applying a change. Read back before discarding the undo record.
            $writeError = $_.Exception.Message
        }
        $after = Get-SelectedAdapter
        if ($after.State -eq 'Enabled') {
            $records.DeleteValue($card.ID, $false)
            $after.Record = ''
        }
        if ($after.State -ne $target) { throw "未达到预期状态，请重新检测。 $writeError" }
        $result = @($after)
    }
    ConvertTo-Json -InputObject $result -Depth 3 -Compress
} catch {
    [Console]::WriteLine($_.Exception.Message)
    exit 1
} finally {
    if ($null -ne $records) { $records.Dispose() }
    if ($locked) { $mutex.ReleaseMutex() }
    if ($null -ne $mutex) { $mutex.Dispose() }
}
