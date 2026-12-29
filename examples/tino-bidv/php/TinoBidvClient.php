<?php

declare(strict_types=1);

final class TinoBidvClient
{
    public const BIDV_BIN = '970418';

    private string $serviceRoot;
    private string $apiToken;
    private int $timeout;

    public function __construct(
        int|string $serviceId,
        string $apiToken,
        string $baseUrl = 'https://api.tino.vn',
        bool $useV1Gateway = false,
        int $timeout = 105
    ) {
        $sid = trim((string) $serviceId);
        $this->apiToken = trim($apiToken);
        $prefix = $useV1Gateway ? '/v1/service/' : '/service/';
        $this->serviceRoot = rtrim($baseUrl, '/') . $prefix . $sid . '/tinopay';
        $this->timeout = $timeout;
    }

    public function request(string $method, string $path = '', ?array $payload = null, array $query = []): array
    {
        $url = $this->serviceRoot . $path;
        $cleanQuery = array_filter($query, static fn ($v) => $v !== null && $v !== '');
        if (!empty($cleanQuery)) {
            $url .= '?' . http_build_query($cleanQuery);
        }

        $headers = [
            'Accept: application/json',
            'Authorization: Bearer ' . $this->apiToken,
        ];

        $ch = curl_init($url);
        curl_setopt_array($ch, [
            CURLOPT_CUSTOMREQUEST  => strtoupper($method),
            CURLOPT_RETURNTRANSFER => true,
            CURLOPT_CONNECTTIMEOUT => 10,
            CURLOPT_TIMEOUT        => $this->timeout,
        ]);

        if ($payload !== null) {
            $json = json_encode($payload, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
            $headers[] = 'Content-Type: application/json';
            curl_setopt($ch, CURLOPT_POSTFIELDS, $json);
        }

        curl_setopt($ch, CURLOPT_HTTPHEADER, $headers);
        $raw = curl_exec($ch);
        $status = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
        $curlErr = curl_error($ch);
        curl_close($ch);

        if ($raw === false) {
            return [
                'http_status' => 0,
                'ok'          => false,
                'error_code'  => 'NETWORK_ERROR',
                'body'        => ['message' => $curlErr],
            ];
        }

        $decoded = json_decode((string) $raw, true);
        $body = is_array($decoded) ? $decoded : ['raw' => (string) $raw];
        $errList = isset($body['error']) && is_array($body['error']) ? $body['error'] : [];

        return [
            'http_status' => $status,
            'ok'          => $status >= 200 && $status < 300,
            'error_code'  => $errList[0] ?? null,
            'body'        => $body,
        ];
    }

    public function getMerchant(): array
    {
        return $this->request('GET', '');
    }

    public function listBankAccounts(): array
    {
        return $this->request('GET', '/bank-accounts');
    }

    public function linkBidvPersonal(
        string $accountNo,
        string $accountHolderName,
        string $identity,
        string $phone,
        string $vaNumber,
        string $hintName = ''
    ): array {
        $payload = [
            'account_no'          => $accountNo,
            'account_holder_name' => $accountHolderName,
            'identity'            => $identity,
            'phone'               => $phone,
            'va_number'           => $vaNumber,
        ];
        if ($hintName !== '') {
            $payload['hint_name'] = $hintName;
        }
        return $this->request('POST', '/bank-links/bidv-personal', $payload);
    }

    public function confirmBidvPersonal(
        string $confirmId,
        string $bankAccountId,
        string $vaNumber,
        string $otp
    ): array {
        return $this->request('POST', '/bank-links/bidv-personal/confirm', [
            'confirm_id'      => $confirmId,
            'bank_account_id' => $bankAccountId,
            'va_number'       => $vaNumber,
            'otp'             => trim($otp),
        ]);
    }

    public function resendBidvPersonalOtp(string $bankAccountId, string $vaNumber): array
    {
        return $this->request('POST', '/bank-links/bidv-personal/resend-otp', [
            'bank_account_id' => $bankAccountId,
            'va_number'       => $vaNumber,
        ]);
    }

    public function requestBidvBusinessLink(
        string $name,
        string $phone,
        bool $hasBidvAccount = true,
        string $note = ''
    ): array {
        return $this->request('POST', '/bank-links/bidv-business', [
            'name'             => $name,
            'phone'            => $phone,
            'has_bidv_account' => $hasBidvAccount,
            'note'             => $note,
        ]);
    }

    public function listVirtualAccounts(string $bankAccountId): array
    {
        return $this->request('GET', "/bank-accounts/{$bankAccountId}/virtual-accounts");
    }

    public function createVirtualAccount(
        string $bankAccountId,
        string $vaNumber,
        string $hintName = '',
        string $accountName = ''
    ): array {
        $payload = ['va_number' => $vaNumber];
        if ($hintName !== '') {
            $payload['hint_name'] = $hintName;
        }
        if ($accountName !== '') {
            $payload['account_name'] = $accountName;
        }
        return $this->request('POST', "/bank-accounts/{$bankAccountId}/virtual-accounts", $payload);
    }

    public function confirmVirtualAccount(
        string $bankAccountId,
        string $confirmId,
        string $vaNumber,
        string $otp,
        string $hintName = ''
    ): array {
        $payload = [
            'confirm_id' => $confirmId,
            'va_number'  => $vaNumber,
            'otp'        => trim($otp),
        ];
        if ($hintName !== '') {
            $payload['hint_name'] = $hintName;
        }
        return $this->request('POST', "/bank-accounts/{$bankAccountId}/virtual-accounts/confirm", $payload);
    }

    public function deleteVirtualAccount(string $bankAccountId, int|string $vaId): array
    {
        return $this->request('DELETE', "/bank-accounts/{$bankAccountId}/virtual-accounts/{$vaId}");
    }

    public function createWebhook(
        string $name,
        string $bankAccountId,
        string $url,
        string $event = 'in',
        string $token = '',
        bool $skipIfNoCode = false
    ): array {
        $payload = [
            'name'            => $name,
            'bank_account_id' => $bankAccountId,
            'url'             => $url,
            'event'           => $event,
            'skip_if_no_code' => $skipIfNoCode,
            'status'          => 'active',
        ];
        if ($token !== '') {
            $payload['token'] = $token;
        }
        return $this->request('POST', '/webhooks', $payload);
    }

    public function listTransactions(
        string $type = 'in',
        string $webhookStatus = '',
        string $virtualAccount = '',
        string $from = '',
        string $to = '',
        int $page = 1,
        int $perPage = 50
    ): array {
        return $this->request('GET', '/transactions', null, [
            'type'            => $type,
            'webhook_status'  => $webhookStatus,
            'virtual_account' => $virtualAccount,
            'from'            => $from,
            'to'              => $to,
            'page'            => $page,
            'per_page'        => min($perPage, 100),
        ]);
    }

    public static function verifyWebhookToken(string $expectedToken, ?string $authHeader, ?string $allpayHeader): bool
    {
        $expected = trim($expectedToken);
        if ($expected === '') {
            return false;
        }
        $auth = trim((string) $authHeader);
        if (stripos($auth, 'Apikey ') === 0) {
            $got = trim(substr($auth, 7));
        } else {
            $got = trim((string) $allpayHeader);
        }
        return $got !== '' && hash_equals($expected, $got);
    }

    public static function buildVietQrImageUrl(
        string $vaAccountNumber,
        int $amount,
        string $orderCode,
        string $accountName = '',
        string $template = 'compact2'
    ): string {
        $params = [
            'amount'  => $amount,
            'addInfo' => $orderCode,
        ];
        if ($accountName !== '') {
            $params['accountName'] = $accountName;
        }
        return sprintf(
            'https://img.vietqr.io/image/%s-%s-%s.png?%s',
            self::BIDV_BIN,
            rawurlencode($vaAccountNumber),
            rawurlencode($template),
            http_build_query($params)
        );
    }
}
