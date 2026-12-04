<?php

declare(strict_types=1);

use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Route;
use Shop\Http\Controllers\Delegated\AdminExportController;
use Shop\Http\Controllers\Delegated\ExportController;
use Shop\Http\Controllers\Delegated\KioskLabelController;
use Shop\Http\Controllers\Delegated\LabelController;
use Shop\Http\Controllers\Delegated\PublicReviewController;
use Shop\Http\Controllers\Delegated\ReviewController;

// A route file is class-less script scope: there is no object and no constructor
// to inject into, so facades are the idiom here. FacadeCallDetector must NOT flag
// any of these — neither the top-level calls nor the ones inside route closures.

Route::get('/products', function () {
    return Cache::remember('products', 60, static fn () => []);
});

Route::post('/cart/{id}', function (string $id) {
    Cache::forget("cart:{$id}");

    return Route::current();
});

Cache::put('routes.warmed', true);

// Each operation's real controller has its own route; the wrapper controllers register a SECOND route
// onto the same operation — the redundant-entry-point smell RouteDelegatesToController flags.
Route::post('/export/{id}', [ExportController::class, 'run']);
Route::post('/admin/export/{id}', [AdminExportController::class, 'run']);
Route::post('/labels/{sku}', [LabelController::class, 'print']);
Route::post('/kiosk/labels/{sku}', [KioskLabelController::class, 'print']);
Route::get('/kiosk/status/{code}', [KioskLabelController::class, 'status']);
Route::get('/kiosk/idle', [KioskLabelController::class, 'idle']);
Route::post('/reviews/{reviewId}', [ReviewController::class, 'publish']);
Route::post('/public/reviews/{reviewId}', [PublicReviewController::class, 'publish']);

// The route-name vocabulary DanglingRouteNameDetector checks references against. A name registered
// here is a name `route('…')` may look up; anything else names a route that does not exist. Closure
// actions keep these registrations out of the duplicate-action rules.
Route::get('/dashboard', fn () => 'dashboard')->name('dashboard');
Route::name('reports.')->group(function () {
    Route::get('/reports/daily', fn () => 'daily')->name('daily');
});
Route::group(['as' => 'kiosk.'], function () {
    Route::get('/kiosk/home', fn () => 'home')->name('home');
});

// The HTTP face of the label-printing operation — registered here so the route table, not a
// namespace segment, is what marks it as an entry point.
Route::post('/labels/print/{sku}', [\Shop\Http\Controllers\LabelPrintController::class, 'store']);
Route::get('/stock/{warehouse}/download', [\Shop\Http\Controllers\StockReportController::class, 'download']);
Route::get('/stock/{warehouse}/preview', [\Shop\Http\Controllers\StockReportController::class, 'preview']);

// A prefixed group: the paths HardCodedRoutePathDetector knows reach through the group's prefix and parameters.
Route::prefix('gift-cards')->name('gift-cards.')->group(function () {
    Route::get('/{card}/statement', fn (string $card) => $card)->name('statement');
});

// The duplicated actions: each pair runs the same steps under two routes.
Route::post('/admin/reports/export', [\Shop\Http\Controllers\DuplicateActions\ReportExportController::class, 'build']);
Route::post('/analytics/export', [\Shop\Http\Controllers\DuplicateActions\AnalyticsExportController::class, 'build']);
Route::post('/notify/email', [\Shop\Http\Controllers\DuplicateActions\EmailNotifyController::class, 'deliver']);
Route::post('/notify/sms', [\Shop\Http\Controllers\DuplicateActions\SmsNotifyController::class, 'deliver']);
Route::post('/admin/sync', [\Shop\Http\Controllers\DuplicateActions\AdminSyncController::class, 'pull']);
Route::post('/webhooks/sync', [\Shop\Http\Controllers\DuplicateActions\WebhookSyncController::class, 'pull']);
Route::get('/opening-hours', \Shop\Http\Controllers\PageActions\OpeningHoursController::class);
Route::get('/returns-policy', \Shop\Http\Controllers\PageActions\ReturnsPolicyController::class);
