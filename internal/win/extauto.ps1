# PDM — loads the unpacked extension through the browser's own extensions page by
# doing what the user would do there: switch on "Developer mode", press "Load unpacked" and
# pick the folder. It uses Windows UI Automation, so it all happens visibly on screen.
# Browsers no longer allow installing an unpacked extension silently (Chrome 137 removed
# --load-extension), so this is the only automatic way left.
#
# Input (environment):  HZ_EXT_DIR  folder to load
#                       HZ_PROC     browser process name without .exe (chrome, msedge, brave…)
#                       HZ_TIMEOUT  seconds to give up after
# Output lines:         STEP:<what happens now>   then   OK   or   ERR:<reason>

$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes

$AE = [System.Windows.Automation.AutomationElement]
$TS = [System.Windows.Automation.TreeScope]
$CT = [System.Windows.Automation.ControlType]

$dir = $env:HZ_EXT_DIR
$proc = $env:HZ_PROC
$deadline = (Get-Date).AddSeconds([int]$env:HZ_TIMEOUT)

function Say([string]$s) { [Console]::Out.WriteLine($s); [Console]::Out.Flush() }
function Fail([string]$s) { Say ('ERR:' + $s); exit 1 }
function TimeLeft { return ((Get-Date) -lt $deadline) }

function Prop($p, $v) { return [System.Windows.Automation.PropertyCondition]::new($p, $v) }
function Any($a, $b) { return [System.Windows.Automation.OrCondition]::new([System.Windows.Automation.Condition[]]@($a, $b)) }
function Both($a, $b) { return [System.Windows.Automation.AndCondition]::new([System.Windows.Automation.Condition[]]@($a, $b)) }
function TypeIs($t) { return (Prop ($AE::ControlTypeProperty) $t) }

function BrowserPids {
  return @(Get-Process -Name $proc -ErrorAction SilentlyContinue | ForEach-Object { $_.Id })
}

# The browser's top-level windows; the extensions page (by its title) first.
function BrowserWindows {
  $pids = BrowserPids
  $first = @(); $rest = @()
  try { $wins = $AE::RootElement.FindAll($TS::Children, (TypeIs ($CT::Window))) } catch { return @() }
  foreach ($w in $wins) {
    try {
      if ($pids -contains $w.Current.ProcessId) {
        if ($w.Current.Name -match 'extension|uzant|eklenti') { $first += $w } else { $rest += $w }
      }
    } catch {}
  }
  return @($first + $rest)
}

function Usable($e) {
  try { return ($null -ne $e) -and (-not $e.Current.IsOffscreen) -and $e.Current.IsEnabled } catch { return $false }
}

function FindById($root, [string]$id) {
  try { return $root.FindFirst($TS::Descendants, (Prop ($AE::AutomationIdProperty) $id)) } catch { return $null }
}

# A button / check box / toggle whose name matches the pattern (any language we know of).
function FindByName($root, [string]$rx) {
  $cond = Any (TypeIs ($CT::Button)) (TypeIs ($CT::CheckBox))
  try { $all = $root.FindAll($TS::Descendants, $cond) } catch { return $null }
  foreach ($e in $all) {
    try { if (($e.Current.Name -match $rx) -and (Usable $e)) { return $e } } catch {}
  }
  return $null
}

# Chrome, Brave, Vivaldi, Opera: ids "loadUnpacked" / "devMode". Edge and others: by name.
function FindLoad($w) {
  $e = FindById $w 'loadUnpacked'
  if (Usable $e) { return $e }
  return FindByName $w '(load unpacked|unpacked|paketlenmemi|paketten .*kar)'
}
function FindDev($w) {
  $e = FindById $w 'devMode'
  if ($null -ne $e) { return $e }
  return FindByName $w '(developer mode|geli.tirici mod)'
}

function ToggleState($e) {
  try { return $e.GetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern).Current.ToggleState.ToString() } catch { return '' }
}

function ClickAt($e) {
  if (-not ('HzMouse' -as [type])) {
    Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class HzMouse {
  [DllImport("user32.dll")] static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] static extern void mouse_event(uint f, uint x, uint y, uint d, UIntPtr e);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  public static void Click(int x, int y) {
    SetCursorPos(x, y);
    mouse_event(2, 0, 0, 0, UIntPtr.Zero);
    mouse_event(4, 0, 0, 0, UIntPtr.Zero);
  }
}
'@
  }
  $r = $e.Current.BoundingRectangle
  [HzMouse]::Click([int]($r.X + $r.Width / 2), [int]($r.Y + $r.Height / 2))
}

function Press($e) {
  try { $e.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke(); return } catch {}
  try { $e.GetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern).Toggle(); return } catch {}
  ClickAt $e
}

function PressToggle($e) {
  try { $e.GetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern).Toggle(); return } catch {}
  Press $e
}

# ---------- 1. the extensions page, developer mode, "Load unpacked" ----------
Say 'STEP:Waiting for the extensions page…'
$load = $null
$sawPage = $false
$devPressedAt = $null
while (TimeLeft) {
  foreach ($w in (BrowserWindows)) {
    $l = FindLoad $w
    if ($null -ne $l) { $load = $l; break }
    $d = FindDev $w
    if ($null -ne $d) {
      $sawPage = $true
      $st = ToggleState $d
      $again = ($null -eq $devPressedAt) -or (($st -eq 'Off') -and ((Get-Date) - $devPressedAt).TotalSeconds -gt 5)
      if ($st -ne 'On' -and $again) {
        # never switch it off: only pressed when it is known to be off, or once when unknown
        Say 'STEP:Turning on Developer mode…'
        PressToggle $d
        $devPressedAt = Get-Date
      }
      break
    }
  }
  if ($null -ne $load) { break }
  Start-Sleep -Milliseconds 600
}
if ($null -eq $load) {
  if ($sawPage) { Fail 'The Load unpacked button was not found' }
  Fail 'The browser extensions page was not found'
}

Say 'STEP:Loading the unpacked extension…'
Press $load

# ---------- 2. the folder picker ----------
$dlg = $null
while ((TimeLeft) -and ($null -eq $dlg)) {
  $pids = BrowserPids
  foreach ($root in @($AE::RootElement) + @(BrowserWindows)) {
    try {
      foreach ($c in $root.FindAll($TS::Children, (Prop ($AE::ClassNameProperty) '#32770'))) {
        if ($pids -contains $c.Current.ProcessId) { $dlg = $c; break }
      }
    } catch {}
    if ($null -ne $dlg) { break }
  }
  if ($null -eq $dlg) { Start-Sleep -Milliseconds 400 }
}
if ($null -eq $dlg) { Fail 'The folder picker did not open' }

Say 'STEP:Selecting the extension folder…'
Start-Sleep -Milliseconds 400
$edit = $null
foreach ($id in @('1152', '1148')) {
  $c = Both (TypeIs ($CT::Edit)) (Prop ($AE::AutomationIdProperty) $id)
  try { $edit = $dlg.FindFirst($TS::Descendants, $c) } catch {}
  if ($null -ne $edit) { break }
}
if ($null -eq $edit) {
  try {
    foreach ($c in $dlg.FindAll($TS::Descendants, (TypeIs ($CT::Edit)))) { if (Usable $c) { $edit = $c } }
  } catch {}
}
if ($null -eq $edit) { Fail 'The folder box was not found' }
try {
  $edit.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern).SetValue($dir)
} catch { Fail ('Could not type the folder: ' + $_.Exception.Message) }
Start-Sleep -Milliseconds 300

$ok = $null
try {
  $ok = $dlg.FindFirst($TS::Descendants, (Both (TypeIs ($CT::Button)) (Prop ($AE::AutomationIdProperty) '1')))
} catch {}
if ($null -ne $ok) {
  Press $ok
} else {
  try { $edit.SetFocus() } catch {}
  Add-Type -AssemblyName System.Windows.Forms
  [System.Windows.Forms.SendKeys]::SendWait('{ENTER}')
}

# the picker closes when the folder was accepted
$until = (Get-Date).AddSeconds(8)
$closed = $false
while ((Get-Date) -lt $until) {
  try { $null = $dlg.Current.Name; Start-Sleep -Milliseconds 300 } catch { $closed = $true; break }
}
if (-not $closed) { Fail 'The folder picker did not close' }
Say 'OK'
exit 0
