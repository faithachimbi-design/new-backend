<?php
/**
 * Connecta API Reverse Proxy Bridge (PHP)
 * 
 * This PHP script acts as a high-performance proxy bridge forwarding incoming 
 * HTTP requests from your web server / localhost / shared hosting environment
 * directly to the Connecta Golang backend server.
 * 
 * Features:
 *  - Full HTTP Verb Support (GET, POST, PUT, DELETE, PATCH, OPTIONS, HEAD)
 *  - Automated Header & Bearer Token Forwarding
 *  - JSON Payloads, Form Data & Multipart File Uploads
 *  - Built-in CORS preflight negotiation
 *  - Custom Timeout & Connection Error Resilience
 */

declare(strict_types=1);

// ============================================================
// 1. CONFIGURATION
// ============================================================

// Set your Go backend URL (adjust port if running on different port, e.g. 8080 or 3000)
$backendHost = getenv('CONNECTA_BACKEND_URL') ?: 'http://127.0.0.1:8080';

// Maximum timeout for upstream requests in seconds
$timeoutSeconds = 60;

// Allowed CORS Origins (* or your frontend domains)
$allowedOrigins = ['*'];

// ============================================================
// 2. CORS & PREFLIGHT HANDLING
// ============================================================

$origin = $_SERVER['HTTP_ORIGIN'] ?? '*';
if (in_array('*', $allowedOrigins, true) || in_array($origin, $allowedOrigins, true)) {
    header("Access-Control-Allow-Origin: {$origin}");
    header("Access-Control-Allow-Credentials: true");
    header("Access-Control-Allow-Methods: GET, POST, PUT, DELETE, PATCH, OPTIONS, HEAD");
    header("Access-Control-Allow-Headers: Authorization, Content-Type, X-Requested-With, Accept, Origin, Cache-Control, X-RateLimit-Limit, X-RateLimit-Remaining");
    header("Access-Control-Expose-Headers: Authorization, X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset");
}

// Handle preflight OPTIONS requests immediately
if ($_SERVER['REQUEST_METHOD'] === 'OPTIONS') {
    http_response_code(204);
    exit(0);
}

// ============================================================
// 3. EXTRACT REQUEST DETAILS
// ============================================================

$requestMethod = $_SERVER['REQUEST_METHOD'] ?? 'GET';
$requestUri    = $_SERVER['REQUEST_URI'] ?? '/';
$queryString   = $_SERVER['QUERY_STRING'] ?? '';

// Determine target endpoint path (stripping proxy script name if accessed directly)
$scriptName = $_SERVER['SCRIPT_NAME'] ?? '';
$path = parse_url($requestUri, PHP_URL_PATH) ?? '/';

// If called like /proxy.php/api/auth/login or /proxy.php?endpoint=/api/auth/login
if (isset($_GET['endpoint'])) {
    $targetPath = '/' . ltrim($_GET['endpoint'], '/');
    // Remove proxy internal param from query string if needed
    $queryParams = $_GET;
    unset($queryParams['endpoint']);
    $queryString = http_build_query($queryParams);
} else {
    // Strip proxy.php if present in path
    if (strpos($path, basename($scriptName)) !== false) {
        $targetPath = substr($path, strpos($path, basename($scriptName)) + strlen(basename($scriptName)));
        if (empty($targetPath)) {
            $targetPath = '/';
        }
    } else {
        $targetPath = $path;
    }
}

// Build final Upstream URL
$targetUrl = rtrim($backendHost, '/') . $targetPath;
if (!empty($queryString)) {
    $targetUrl .= '?' . $queryString;
}

// ============================================================
// 4. PREPARE HEADERS FOR UPSTREAM
// ============================================================

$forwardHeaders = [];
$headers = getallheaders();

$ignoredHeaders = [
    'host',
    'content-length',
    'connection',
    'accept-encoding',
    'transfer-encoding'
];

foreach ($headers as $name => $value) {
    if (!in_array(strtolower($name), $ignoredHeaders, true)) {
        $forwardHeaders[] = "{$name}: {$value}";
    }
}

// Ensure Client IP header is passed accurately
$clientIp = $_SERVER['HTTP_CF_CONNECTING_IP'] ?? $_SERVER['HTTP_X_FORWARDED_FOR'] ?? $_SERVER['REMOTE_ADDR'] ?? '';
if (!empty($clientIp)) {
    $forwardHeaders[] = "X-Forwarded-For: {$clientIp}";
    $forwardHeaders[] = "X-Real-IP: {$clientIp}";
}

// ============================================================
// 5. PREPARE REQUEST BODY
// ============================================================

$rawInput = file_get_contents('php://input');

// Check if this is a multipart/form-data with file uploads
$isMultipart = isset($_SERVER['CONTENT_TYPE']) && stripos($_SERVER['CONTENT_TYPE'], 'multipart/form-data') !== false;

// ============================================================
// 6. INITIALIZE AND EXECUTE CURL PROXY REQUEST
// ============================================================

$ch = curl_init();

curl_setopt_array($ch, [
    CURLOPT_URL            => $targetUrl,
    CURLOPT_CUSTOMREQUEST  => $requestMethod,
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HEADER         => true,
    CURLOPT_FOLLOWLOCATION => true,
    CURLOPT_MAXREDIRS      => 5,
    CURLOPT_TIMEOUT        => $timeoutSeconds,
    CURLOPT_CONNECTTIMEOUT => 10,
    CURLOPT_SSL_VERIFYPEER => false,
    CURLOPT_SSL_VERIFYHOST => false,
]);

// Handle Body depending on request type
if (in_array($requestMethod, ['POST', 'PUT', 'PATCH', 'DELETE'], true)) {
    if ($isMultipart && (!empty($_FILES) || !empty($_POST))) {
        // Rebuild multipart payload
        $postData = $_POST;
        foreach ($_FILES as $key => $file) {
            if (is_array($file['tmp_name'])) {
                foreach ($file['tmp_name'] as $idx => $tmpName) {
                    if (!empty($tmpName) && is_uploaded_file($tmpName)) {
                        $postData["{$key}[{$idx}]"] = new CURLFile(
                            $tmpName,
                            $file['type'][$idx] ?? 'application/octet-stream',
                            $file['name'][$idx] ?? 'file'
                        );
                    }
                }
            } else {
                if (!empty($file['tmp_name']) && is_uploaded_file($file['tmp_name'])) {
                    $postData[$key] = new CURLFile(
                        $file['tmp_name'],
                        $file['type'] ?? 'application/octet-stream',
                        $file['name'] ?? 'file'
                    );
                }
            }
        }
        curl_setopt($ch, CURLOPT_POSTFIELDS, $postData);
    } else {
        // Raw JSON or query encoded body
        curl_setopt($ch, CURLOPT_POSTFIELDS, $rawInput);
    }
}

curl_setopt($ch, CURLOPT_HTTPHEADER, $forwardHeaders);

// Execute cURL request
$response = curl_exec($ch);

// Check for network or connectivity failure
if ($response === false) {
    $curlError  = curl_error($ch);
    $curlErrNo  = curl_errno($ch);
    curl_close($ch);

    http_response_code(502);
    header('Content-Type: application/json');
    echo json_encode([
        'success'      => false,
        'error'        => 'Upstream Connecta backend is unavailable or unreachable.',
        'target_url'   => $targetUrl,
        'curl_errno'   => $curlErrNo,
        'curl_error'   => $curlError,
        'advice'       => 'Verify that your Golang server is running on ' . $backendHost,
        'timestamp'    => time()
    ], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES);
    exit(1);
}

// ============================================================
// 7. PARSE & RETURN RESPONSE
// ============================================================

$headerSize = curl_getinfo($ch, CURLINFO_HEADER_SIZE);
$httpCode   = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

$rawHeaders = substr($response, 0, $headerSize);
$body       = substr($response, $headerSize);

// Forward HTTP status code
http_response_code($httpCode);

// Forward upstream response headers
$headerLines = explode("\r\n", $rawHeaders);
foreach ($headerLines as $line) {
    if (empty($line) || stripos($line, 'HTTP/') === 0) {
        continue;
    }
    
    // Skip transfer-encoding chunked or connection headers that PHP handles
    if (stripos($line, 'Transfer-Encoding:') === 0 || stripos($line, 'Connection:') === 0) {
        continue;
    }
    
    header($line, false);
}

// Output response body
echo $body;
