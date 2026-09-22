# Stage-15 live presign check: agent login -> upload photo -> GET detail ->
# verify SigV4 params -> GET signed URL against the real B2 bucket.
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Net.Http
$base = 'http://127.0.0.1:8080'
$propId = $args[0]

$cookies = New-Object System.Net.CookieContainer
$handler = New-Object System.Net.Http.HttpClientHandler
$handler.CookieContainer = $cookies
$handler.AllowAutoRedirect = $false
$client = New-Object System.Net.Http.HttpClient($handler)

$login = New-Object System.Net.Http.StringContent('{"email":"live-presign@example.com","password":"password123"}', [Text.Encoding]::UTF8, 'application/json')
$lres = $client.PostAsync("$base/api/v1/auth/login", $login).Result
Write-Output "agent login: $($lres.StatusCode)"

$form = New-Object System.Net.Http.MultipartFormDataContent
$bytes = [IO.File]::ReadAllBytes("$PSScriptRoot\..\stage15-pixel.png")
$fileContent = New-Object System.Net.Http.ByteArrayContent(, $bytes)
$fileContent.Headers.ContentType = 'image/png'
$form.Add($fileContent, 'photo', 'pixel.png')
$ures = $client.PostAsync("$base/api/v1/properties/$propId/media", $form).Result
$utext = $ures.Content.ReadAsStringAsync().Result
Write-Output "upload: $($ures.StatusCode) $utext"

foreach ($q in @('', '?og=1')) {
  $dres = $client.GetAsync("$base/api/v1/properties/$propId$q").Result
  $d = $dres.Content.ReadAsStringAsync().Result | ConvertFrom-Json
  $cover = $d.cover_thumbnail_url
  Write-Output "detail$q status: $($dres.StatusCode)"
  Write-Output "cover$q : $cover"
  if ($cover -notmatch 'X-Amz-Signature=') { Write-Output "FAIL: cover$q not signed"; exit 1 }
  $expires = ([Uri]$cover).Query -replace '.*X-Amz-Expires=(\d+).*', '$1'
  Write-Output "X-Amz-Expires$q : $expires"
  $gres = $client.GetAsync($cover).Result
  $glen = ($gres.Content.ReadAsStringAsync().Result).Length
  Write-Output "signed GET$q : $($gres.StatusCode) bytes~$glen"
  if ($gres.StatusCode -ne 'OK') { Write-Output "FAIL: signed GET$q -> $($gres.StatusCode)"; exit 1 }
}
Write-Output 'LIVE PRESIGN CHECK: PASS'
