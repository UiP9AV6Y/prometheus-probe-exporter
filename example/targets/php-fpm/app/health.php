<?php

$localtime = localtime(time(), true);

if ($localtime['tm_min']%2 == 0) {
    $code = 200;
    $text = 'OK';
} else {
    $code = 500;
    $text = 'Internal Server Error';
}

$protocol = (isset($_SERVER['SERVER_PROTOCOL']) ? $_SERVER['SERVER_PROTOCOL'] : 'HTTP/1.0');
$rsp = array('status' => $text);

header($protocol . ' ' . $code . ' ' . $text);
header('Content-Type: application/json; charset=utf-8');
echo json_encode($rsp);
