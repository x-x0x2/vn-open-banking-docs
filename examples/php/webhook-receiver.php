<?php

declare(strict_types=1);

require_once __DIR__ . '/TingeeClient.php';

header('Content-Type: application/json; charset=utf-8');

$clientId = (string) (getenv('TINGEE_CLIENT_ID') ?: '');
$secretToken = (string) (getenv('TINGEE_SECRET_TOKEN') ?: '');
$webhookSecret = (string) (getenv('TINGEE_WEBHOOK_SECRET') ?: $secretToken);
$env = (string) (getenv('TINGEE_ENV') ?: 'prod');

$client = new TingeeClient($clientId, $secretToken, $env, null, $webhookSecret);

$rawBody = (string) file_get_contents('php://input');
$payload = json_decode($rawBody, true);
if (!is_array($payload)) {
    http_response_code(400);
    echo json_encode(['code' => '400', 'message' => 'Invalid JSON']);
    exit;
}

$webhookType = strtolower(trim((string) ($_SERVER['HTTP_WEBHOOK_TYPE'] ?? '')));
if ($webhookType === 'url-validation' || (($payload['event'] ?? '') === 'url-validation')) {
    $plainToken = (string) ($payload['plainToken'] ?? '');
    if ($plainToken === '') {
        http_response_code(400);
        echo json_encode(['code' => '400', 'message' => 'Missing plainToken']);
        exit;
    }
    http_response_code(200);
    echo json_encode($client->buildUrlValidationResponse($plainToken));
    exit;
}

$timestamp = trim((string) ($_SERVER['HTTP_X_REQUEST_TIMESTAMP'] ?? ''));
$signature = trim((string) ($_SERVER['HTTP_X_SIGNATURE'] ?? ''));

if (!$client->verifyWebhookSignature($timestamp, $rawBody, $signature)) {
    http_response_code(401);
    echo json_encode(['code' => '97', 'message' => 'Invalid signature']);
    exit;
}

$eventType = strtolower(trim((string) ($payload['type'] ?? '')));
if ($eventType === 'bank-link') {
    http_response_code(200);
    echo json_encode(['code' => '00', 'message' => 'Success']);
    exit;
}

if ($eventType === 'bank-delete-va') {
    http_response_code(200);
    echo json_encode(['code' => '00', 'message' => 'Success']);
    exit;
}

$transactionCode = trim((string) ($payload['transactionCode'] ?? ''));
$amount = (float) ($payload['amount'] ?? 0);
$content = trim((string) ($payload['content'] ?? ''));

if ($transactionCode !== '' && $amount > 0) {
    error_log(json_encode([
        'event'           => 'tingee_transaction_received',
        'transactionCode' => $transactionCode,
        'amount'          => $amount,
        'content'         => $content,
    ], JSON_UNESCAPED_UNICODE));
}

http_response_code(200);
echo json_encode(['code' => '00', 'message' => 'Success']);
