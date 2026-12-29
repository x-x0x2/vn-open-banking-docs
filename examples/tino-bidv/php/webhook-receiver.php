<?php

declare(strict_types=1);

require_once __DIR__ . '/TinoBidvClient.php';

header('Content-Type: application/json; charset=utf-8');

if (($_SERVER['REQUEST_METHOD'] ?? 'GET') !== 'POST') {
    http_response_code(405);
    echo json_encode(['error' => 'method_not_allowed']);
    exit;
}

$expectedToken = (string) (getenv('TINOPAY_WEBHOOK_TOKEN') ?: 'YOUR_TINOPAY_WEBHOOK_TOKEN');
$authHeader = $_SERVER['HTTP_AUTHORIZATION'] ?? ($_SERVER['REDIRECT_HTTP_AUTHORIZATION'] ?? null);
$allpayHeader = $_SERVER['HTTP_ALLPAY_TOKEN'] ?? null;

if (!TinoBidvClient::verifyWebhookToken($expectedToken, $authHeader, $allpayHeader)) {
    http_response_code(401);
    echo json_encode(['error' => 'invalid_token']);
    exit;
}

$rawBody = (string) file_get_contents('php://input');
$payload = json_decode($rawBody, true);
if (!is_array($payload)) {
    http_response_code(400);
    echo json_encode(['error' => 'invalid_json']);
    exit;
}

$txId = trim((string) ($payload['transaction_id'] ?? ($payload['referenceCode'] ?? '')));
if ($txId === '') {
    http_response_code(400);
    echo json_encode(['error' => 'missing_transaction_id']);
    exit;
}

if (strtolower((string) ($payload['transferType'] ?? '')) !== 'in') {
    http_response_code(200);
    echo json_encode(['success' => true, 'ignored' => true]);
    exit;
}

$pdo = new PDO('sqlite:' . sys_get_temp_dir() . '/tinopay_bidv_webhooks.sqlite');
$pdo->setAttribute(PDO::ATTR_ERRMODE, PDO::ERRMODE_EXCEPTION);
$pdo->exec(
    'CREATE TABLE IF NOT EXISTS tinopay_transactions (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        transaction_id TEXT NOT NULL UNIQUE,
        gateway TEXT NOT NULL,
        account_number TEXT,
        virtual_account TEXT,
        code TEXT,
        content TEXT,
        transfer_type TEXT NOT NULL,
        transfer_amount INTEGER NOT NULL,
        reference_code TEXT,
        transaction_date TEXT
    )'
);

$stmt = $pdo->prepare(
    'INSERT OR IGNORE INTO tinopay_transactions (
        transaction_id, gateway, account_number, virtual_account,
        code, content, transfer_type, transfer_amount, reference_code, transaction_date
    ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)'
);
$stmt->execute([
    $txId,
    (string) ($payload['gateway'] ?? 'BIDV'),
    $payload['accountNumber'] ?? null,
    $payload['virtualAccount'] ?? null,
    $payload['code'] ?? null,
    $payload['content'] ?? null,
    'in',
    (int) ($payload['transferAmount'] ?? 0),
    $payload['referenceCode'] ?? null,
    $payload['transactionDate'] ?? null,
]);

http_response_code(200);
echo json_encode([
    'success'   => true,
    'duplicate' => $stmt->rowCount() === 0,
]);
