<?php

declare(strict_types=1);

class TingeeClient
{
    private string $baseUrl;
    private string $clientId;
    private string $secretToken;
    private string $webhookSecret;
    private ?int $merchantId;

    public function __construct(
        string $clientId,
        string $secretToken,
        string $env = 'prod',
        ?int $merchantId = null,
        string $webhookSecret = ''
    ) {
        $this->clientId = trim($clientId);
        $this->secretToken = trim($secretToken);
        $this->webhookSecret = trim($webhookSecret) !== '' ? trim($webhookSecret) : $this->secretToken;
        $this->merchantId = $merchantId;
        $this->baseUrl = strtolower(trim($env)) === 'uat'
            ? 'https://uat-open-api.tingee.vn'
            : 'https://open-api.tingee.vn';
    }

    public function utc7Timestamp(?\DateTimeInterface $dt = null): string
    {
        $tz = new \DateTimeZone('Asia/Ho_Chi_Minh');
        $now = $dt === null
            ? new \DateTimeImmutable('now', $tz)
            : \DateTimeImmutable::createFromInterface($dt)->setTimezone($tz);
        return $now->format('YmdHisv');
    }

    public function minifyJson(?array $body): string
    {
        if ($body === null || empty($body)) {
            return '{}';
        }
        $encoded = json_encode($body, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
        return $encoded === false ? '{}' : $encoded;
    }

    public function signRequest(?array $body, ?string $timestamp = null): array
    {
        $ts = $timestamp ?: $this->utc7Timestamp();
        $bodyStr = $this->minifyJson($body);
        $signature = strtolower(hash_hmac('sha512', $ts . ':' . $bodyStr, $this->secretToken));

        return [
            'x-request-timestamp' => $ts,
            'x-signature'         => $signature,
            'body_str'            => $bodyStr,
        ];
    }

    public function buildUrlValidationResponse(string $plainToken): array
    {
        return [
            'plainToken'     => $plainToken,
            'encryptedToken' => strtolower(hash_hmac('sha256', $plainToken, $this->webhookSecret)),
        ];
    }

    public function verifyWebhookSignature(string $timestamp, string $rawBody, string $signature): bool
    {
        if ($timestamp === '' || $signature === '') {
            return false;
        }
        $sigNorm = strtolower(trim($signature));
        $base = $timestamp . ':' . $rawBody;
        $secrets = array_values(array_unique(array_filter([$this->secretToken, $this->webhookSecret])));
        foreach ($secrets as $sec) {
            if (hash_equals(strtolower(hash_hmac('sha512', $base, $sec)), $sigNorm)) {
                return true;
            }
        }
        return false;
    }

    private function generateUuidV4(): string
    {
        $bytes = random_bytes(16);
        $bytes[6] = chr((ord($bytes[6]) & 0x0f) | 0x40);
        $bytes[8] = chr((ord($bytes[8]) & 0x3f) | 0x80);
        return vsprintf('%s%s-%s-%s-%s-%s%s%s', str_split(bin2hex($bytes), 4));
    }

    public function send(string $method, string $path, ?array $body = null, array $query = [], int $timeout = 25): array
    {
        $methodUpper = strtoupper($method);
        $signBody = in_array($methodUpper, ['GET', 'DELETE'], true) || $body === null ? null : $body;

        if ($this->merchantId !== null && $signBody !== null && !isset($signBody['merchantId'])) {
            $signBody['merchantId'] = $this->merchantId;
        }

        $signed = $this->signRequest($signBody);
        $url = rtrim($this->baseUrl, '/') . '/' . ltrim($path, '/');
        if (!empty($query)) {
            $url .= '?' . http_build_query($query);
        }

        $headers = [
            'Accept: application/json',
            'Content-Type: application/json',
            'x-client-id: ' . $this->clientId,
            'x-request-timestamp: ' . $signed['x-request-timestamp'],
            'x-signature: ' . $signed['x-signature'],
            'x-request-id: ' . $this->generateUuidV4(),
        ];

        $ch = curl_init($url);
        curl_setopt_array($ch, [
            CURLOPT_RETURNTRANSFER => true,
            CURLOPT_CUSTOMREQUEST  => $methodUpper,
            CURLOPT_HTTPHEADER     => $headers,
            CURLOPT_CONNECTTIMEOUT => 5,
            CURLOPT_TIMEOUT        => $timeout,
            CURLOPT_SSL_VERIFYPEER => true,
            CURLOPT_SSL_VERIFYHOST => 2,
        ]);

        if (!in_array($methodUpper, ['GET', 'DELETE'], true)) {
            curl_setopt($ch, CURLOPT_POSTFIELDS, $signed['body_str']);
        }

        $raw = curl_exec($ch);
        $httpCode = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
        $err = (string) curl_error($ch);
        curl_close($ch);

        if ($raw === false) {
            return ['ok' => false, 'http_code' => 0, 'code' => 'NETWORK', 'message' => $err, 'data' => null];
        }

        $json = json_decode((string) $raw, true);
        if (!is_array($json)) {
            return ['ok' => false, 'http_code' => $httpCode, 'code' => (string) $httpCode, 'message' => 'Invalid JSON response', 'data' => null];
        }

        $code = (string) ($json['code'] ?? '');
        return [
            'ok'        => $code === '00',
            'http_code' => $httpCode,
            'code'      => $code !== '' ? $code : (string) $httpCode,
            'message'   => (string) ($json['message'] ?? ''),
            'data'      => $json['data'] ?? null,
        ];
    }

    public function createVa(array $payload): array
    {
        $payload['appType'] = 'baas';
        return $this->send('POST', '/v1/create-va', $payload);
    }

    public function confirmVa(string $bankBin, string $confirmId, string $otpNumber): array
    {
        return $this->send('POST', '/v1/confirm-va', [
            'bankBin'   => $bankBin,
            'confirmId' => $confirmId,
            'otpNumber' => $otpNumber,
        ]);
    }

    public function deleteVa(string $bankBin, string $vaAccountNumber): array
    {
        $query = [
            'bankBin'         => $bankBin,
            'vaAccountNumber' => $vaAccountNumber,
        ];
        if ($this->merchantId !== null) {
            $query['merchantId'] = $this->merchantId;
        }
        return $this->send('POST', '/v1/delete-va', null, $query);
    }

    public function getVaPaging(int $skipCount = 0, int $maxResultCount = 100): array
    {
        return $this->send('POST', '/v1/get-va-paging', [
            'skipCount'      => $skipCount,
            'maxResultCount' => $maxResultCount,
        ]);
    }

    public function getTransactionsPaging(string $startTime, string $endTime, array $filters = []): array
    {
        return $this->send('POST', '/v1/transaction/get-paging', array_merge([
            'startTime'      => $startTime,
            'endTime'        => $endTime,
            'skipCount'      => 0,
            'maxResultCount' => 100,
        ], $filters));
    }
}
