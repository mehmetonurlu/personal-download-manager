# PDM — loads the unpacked extension through the browser's own extensions page by
# doing what the user would do there: switch on "Developer mode", press "Load unpacked" and
# pick the folder. It uses Windows UI Automation, so it all happens visibly on screen.
# Browsers no longer allow installing an unpacked extension silently (Chrome 137 removed
# --load-extension), so this is the only automatic way left.
#
# The program opens the browser window and types the address of the extensions page into it;
# this script finds the controls on the page.
#
# Input (environment):  HZ_HWND     the browser window to work in
#                       HZ_PROC     browser process name without .exe (chrome, msedge, brave…)
#                       HZ_MODE     "devmode": stop once Developer mode is on
#                       HZ_EXT_DIR  folder to load
#                       HZ_TIMEOUT  seconds to give up after
# Output lines:         STEP:<what happens now>   NAV (the window does not show the extensions
#                       page: type the address again)   then   OK   or   ERR:<reason>

$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class HzWin {
  [DllImport("user32.dll")] static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] static extern void mouse_event(uint f, uint x, uint y, uint d, UIntPtr e);
  [DllImport("user32.dll")] static extern int GetSystemMetrics(int i);
  [DllImport("user32.dll")] static extern IntPtr SetThreadDpiAwarenessContext(IntPtr c);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool IsWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern IntPtr FindWindowEx(IntPtr parent, IntPtr after, string cls, string title);
  // PowerShell itself does not know about display scaling: without this, positions are off
  public static void RealPixels() {
    try { SetThreadDpiAwarenessContext(new IntPtr(-4)); } catch (EntryPointNotFoundException) {}
  }
  public static void Click(int x, int y) {
    bool swapped = GetSystemMetrics(23) != 0;
    SetCursorPos(x, y);
    mouse_event(swapped ? 8u : 2u, 0, 0, 0, UIntPtr.Zero);
    mouse_event(swapped ? 16u : 4u, 0, 0, 0, UIntPtr.Zero);
  }
}
'@
[HzWin]::RealPixels()

$AE = [System.Windows.Automation.AutomationElement]
$TS = [System.Windows.Automation.TreeScope]
$CT = [System.Windows.Automation.ControlType]

$hwnd = [IntPtr][long]$env:HZ_HWND
$dir = $env:HZ_EXT_DIR
$proc = $env:HZ_PROC
$devOnly = ($env:HZ_MODE -eq 'devmode')
$deadline = (Get-Date).AddSeconds([int]$env:HZ_TIMEOUT)

function Say([string]$s) { [Console]::Out.WriteLine($s); [Console]::Out.Flush() }
function Fail([string]$s) { Say ('ERR:' + $s); exit 1 }
function TimeLeft { return ((Get-Date) -lt $deadline) }

function Prop($p, $v) { return [System.Windows.Automation.PropertyCondition]::new($p, $v) }
function Any($a, $b) { return [System.Windows.Automation.OrCondition]::new([System.Windows.Automation.Condition[]]@($a, $b)) }
function Both($a, $b) { return [System.Windows.Automation.AndCondition]::new([System.Windows.Automation.Condition[]]@($a, $b)) }
function TypeIs($t) { return (Prop ($AE::ControlTypeProperty) $t) }

function Usable($e) {
  try { return ($null -ne $e) -and (-not $e.Current.IsOffscreen) -and $e.Current.IsEnabled } catch { return $false }
}

# The names of the two controls. Chrome, Brave, Opera and Vivaldi also give their ids; Edge has
# a page of its own. Languages: en, tr, de, fr, es, it, pt, nl, pl, ru, uk.
$devRx = '(developer mode|geli.tirici modu|entwicklermodus|d.veloppeur|modo.*desarrollador|sviluppator|modo.*(desenvolvedor|programador)|ontwikkelaarsmodus|tryb (dewelopera|programisty)|\u0440\u0430\u0437\u0440\u0430\u0431\u043e\u0442\u0447\u0438\u043a|\u0440\u043e\u0437\u0440\u043e\u0431\u043d\u0438\u043a)'
$loadRx = '(unpacked|paketlenmemi|paketi a.*kle|paketten .*kle|entpackte|non empaquet|non d.compress|descomprimid|sin empaquetar|non pacchettizzat|non compress|sem compacta|descompactad|uitgepakt|rozpakowan|\u0440\u0430\u0441\u043f\u0430\u043a\u043e\u0432\u0430\u043d|\u0440\u043e\u0437\u043f\u0430\u043a\u043e\u0432\u0430\u043d)'

# Looks for both controls in one pass over the window. Browsers build this tree only once
# something asks for it, and the web page's part arrives later: the caller keeps asking.
function FindControls {
  $found = @{ Load = $null; Dev = $null }
  try {
    $root = $AE::FromHandle($hwnd)
    # asking the page itself for a property is what makes the browser fill in its content
    foreach ($d in $root.FindAll($TS::Descendants, (Any (TypeIs ($CT::Document)) (Prop ($AE::ClassNameProperty) 'Chrome_RenderWidgetHostHWND')))) {
      try { $null = $d.Current.Name; $null = $d.FindFirst($TS::Children, [System.Windows.Automation.Condition]::TrueCondition) } catch {}
    }
    $all = $root.FindAll($TS::Descendants, (Any (TypeIs ($CT::Button)) (TypeIs ($CT::CheckBox))))
  } catch { return $found }
  foreach ($e in $all) {
    try {
      $id = $e.Current.AutomationId; $name = $e.Current.Name
      if (($id -ceq 'loadUnpacked') -or ($name -match $loadRx)) {
        if (($null -eq $found.Load) -and (Usable $e)) { $found.Load = $e }
      } elseif (($id -ceq 'devMode') -or ($name -match $devRx)) {
        if ($null -eq $found.Dev) { $found.Dev = $e }
      }
    } catch {}
  }
  return $found
}

function ToggleState($e) {
  try { return $e.GetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern).Current.ToggleState.ToString() } catch { return '' }
}

function ClickAt($e) {
  $r = $e.Current.BoundingRectangle
  if ($r.IsEmpty) { return }
  $null = [HzWin]::SetForegroundWindow($hwnd)
  Start-Sleep -Milliseconds 200
  [HzWin]::Click([int]($r.X + $r.Width / 2), [int]($r.Y + $r.Height / 2))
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
$pressedAt = $null
$notOn = 0
$navs = 0
$lastNav = Get-Date
while (TimeLeft) {
  if (-not [HzWin]::IsWindow($hwnd)) { Fail 'The browser window was closed' }
  $c = FindControls
  if (($null -ne $c.Dev) -or ($null -ne $c.Load)) { $sawPage = $true }
  $st = ''
  if ($null -ne $c.Dev) { $st = ToggleState $c.Dev }
  # the button only shows while Developer mode is on
  if (($null -ne $c.Load) -or ($devOnly -and ($st -eq 'On'))) {
    if ($devOnly) { Say 'OK'; exit 0 }
    $load = $c.Load
    break
  }
  if ($null -ne $c.Dev) {
    if ($st -eq 'On') {
      $notOn = 0
    } else {
      # Never switch it off: right after loading, the page shows the switch off until it has
      # read the setting, so it must stay off for a while; when its state is unknown, the
      # missing button has to be enough and it is pressed only once.
      $notOn++
      $again = ($null -eq $pressedAt) -or (($st -eq 'Off') -and (((Get-Date) - $pressedAt).TotalSeconds -gt 5))
      if (($notOn -ge 3) -and $again) {
        $on = $false
        try { $on = $c.Dev.Current.IsEnabled } catch {}
        if (-not $on) { Fail 'Developer mode cannot be switched on: it is locked by your organization or by parental controls' }
        Say 'STEP:Turning on Developer mode…'
        PressToggle $c.Dev
        $pressedAt = Get-Date
      }
    }
  } elseif ((-not $sawPage) -and ($navs -lt 3) -and (((Get-Date) - $lastNav).TotalSeconds -gt 5)) {
    Say 'NAV'
    $navs++
    $lastNav = Get-Date
  }
  Start-Sleep -Milliseconds 400
}
if ($null -eq $load) {
  if ($devOnly -and $sawPage) { Fail 'Developer mode could not be switched on' }
  if ($sawPage) { Fail 'The Load unpacked button was not found' }
  Fail 'The browser extensions page was not found'
}

Say 'STEP:Loading the unpacked extension…'
Press $load

# ---------- 2. the folder picker ----------
# The browser's visible system dialog. It may run in another process of the browser.
function FindDialog {
  $pids = @(Get-Process -Name $proc -ErrorAction SilentlyContinue | ForEach-Object { $_.Id })
  $h = [IntPtr]::Zero
  while ($true) {
    $h = [HzWin]::FindWindowEx([IntPtr]::Zero, $h, '#32770', [NullString]::Value)
    if ($h -eq [IntPtr]::Zero) { return $null }
    if (-not [HzWin]::IsWindowVisible($h)) { continue }
    try {
      $e = $AE::FromHandle($h)
      if ($pids -contains $e.Current.ProcessId) { return @{ Handle = $h; Element = $e } }
    } catch {}
  }
}

$dlg = $null
$pressedAt = Get-Date
$presses = 1
while ((TimeLeft) -and ($null -eq $dlg)) {
  $dlg = FindDialog
  if ($null -ne $dlg) { break }
  if (($presses -lt 3) -and (((Get-Date) - $pressedAt).TotalSeconds -gt 5)) {
    # the page did not react (it was still loading, or ignores this kind of press): click it
    try { ClickAt $load } catch {}
    $presses++
    $pressedAt = Get-Date
  }
  Start-Sleep -Milliseconds 300
}
if ($null -eq $dlg) { Fail 'The folder picker did not open' }

function Closed { return (-not [HzWin]::IsWindow($dlg.Handle)) -or (-not [HzWin]::IsWindowVisible($dlg.Handle)) }

# The box for the folder name ("1152" when picking folders, "1148" when opening files).
function FindFolderBox {
  foreach ($id in @('1152', '1148')) {
    try {
      $e = $dlg.Element.FindFirst($TS::Descendants, (Both (TypeIs ($CT::Edit)) (Prop ($AE::AutomationIdProperty) $id)))
      if ($null -ne $e) { return $e }
    } catch {}
  }
  return $null
}

Say 'STEP:Selecting the extension folder…'
$edit = $null
$until = (Get-Date).AddSeconds(6)
while (($null -eq $edit) -and ((Get-Date) -lt $until)) { # it fills in after the window shows
  Start-Sleep -Milliseconds 300
  $edit = FindFolderBox
}
if ($null -eq $edit) { Fail 'The folder box was not found' }

Add-Type -AssemblyName System.Windows.Forms
for ($try = 0; ($try -lt 3) -and -not (Closed); $try++) {
  try {
    $edit.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern).SetValue($dir)
  } catch {
    if (Closed) { break }
    if ($try -eq 2) { Fail 'Could not type the folder' }
    Start-Sleep -Milliseconds 500
    continue
  }
  Start-Sleep -Milliseconds 300
  $ok = $null
  try {
    $ok = $dlg.Element.FindFirst($TS::Descendants, (Both (TypeIs ($CT::Button)) (Prop ($AE::AutomationIdProperty) '1')))
  } catch {}
  if (($null -ne $ok) -and ($try -eq 0)) {
    Press $ok
  } else {
    # the button was missing or did nothing: Enter in the box does the same
    try {
      $null = [HzWin]::SetForegroundWindow($dlg.Handle)
      $edit.SetFocus()
      Start-Sleep -Milliseconds 150
      [System.Windows.Forms.SendKeys]::SendWait('{ENTER}')
    } catch {}
  }
  # the picker closes when the folder was accepted
  $until = (Get-Date).AddSeconds(4)
  while (((Get-Date) -lt $until) -and -not (Closed)) { Start-Sleep -Milliseconds 200 }
}
if (-not (Closed)) { Fail 'The folder picker did not close' }
Say 'OK'
exit 0
