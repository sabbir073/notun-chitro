<?php
/**
 * Plugin Name: Alokito Sokal Mover
 * Description: Copies all published stories, photos, dates and categories of this site to the new Ajker Alokito Sokal website. Nothing on this site is changed or deleted. Open Tools → Move to new site.
 * Version: 1.0.0
 * Requires PHP: 7.2
 * Author: Ajker Alokito Sokal
 * License: GPL-2.0-or-later
 */

if ( ! defined( 'ABSPATH' ) ) {
	exit;
}

const ASM_MAX_PHOTO = 25 * 1024 * 1024;

add_action( 'admin_menu', function () {
	add_management_page( 'Move to new site', 'Move to new site', 'manage_options', 'alokito-sokal-mover', 'asm_page' );
} );

add_filter( 'plugin_action_links_' . plugin_basename( __FILE__ ), function ( $links ) {
	array_unshift( $links, '<a href="' . esc_url( admin_url( 'tools.php?page=alokito-sokal-mover' ) ) . '">Open</a>' );
	return $links;
} );

/** Sends one request to the new site and returns its JSON answer, or a WP_Error. */
function asm_call( $path, $body, $type = 'application/json' ) {
	$o = get_option( 'asm_target' );
	if ( empty( $o['url'] ) || empty( $o['key'] ) ) {
		return new WP_Error( 'asm', 'Save the address and key first.' );
	}
	$r = wp_remote_post( $o['url'] . '/api/v1/public/wp-import' . $path, array(
		'timeout'     => 50,
		'redirection' => 0,
		'headers'     => array( 'Authorization' => 'Bearer ' . $o['key'], 'Content-Type' => $type ),
		'body'        => $body,
	) );
	if ( is_wp_error( $r ) ) {
		return new WP_Error( 'asm', 'The new site could not be reached: ' . $r->get_error_message() );
	}
	$code = wp_remote_retrieve_response_code( $r );
	$json = json_decode( wp_remote_retrieve_body( $r ), true );
	if ( 200 !== $code || ! is_array( $json ) ) {
		$msg = isset( $json['error'] ) ? $json['error'] : 'unexpected answer';
		return new WP_Error( 'asm', "The new site answered $code: $msg", $code );
	}
	return $json;
}

function asm_guard() {
	if ( ! current_user_can( 'manage_options' ) || ! check_ajax_referer( 'asm', 'nonce', false ) ) {
		wp_send_json_error( 'Your login has expired. Reload the page.' );
	}
	@ini_set( 'display_errors', '0' ); // a notice from another plugin must not break the answer
	if ( function_exists( 'set_time_limit' ) ) {
		@set_time_limit( 300 );
	}
}

function asm_or_fail( $r ) {
	if ( is_wp_error( $r ) ) {
		wp_send_json_error( $r->get_error_message() );
	}
	return $r;
}

add_action( 'wp_ajax_asm_save', function () {
	asm_guard();
	$url = untrailingslashit( esc_url_raw( trim( wp_unslash( $_POST['url'] ) ), array( 'https' ) ) );
	$key = preg_replace( '/[^a-f0-9]/', '', wp_unslash( $_POST['key'] ) );
	if ( ! $url || 0 !== strpos( $url, 'https://' ) ) {
		wp_send_json_error( 'The address must start with https://' );
	}
	$old = get_option( 'asm_target' );
	if ( ! $key && ! empty( $old['key'] ) && $old['url'] === $url ) {
		$key = $old['key']; // the key field is left empty once a key is saved
	}
	update_option( 'asm_target', array( 'url' => $url, 'key' => $key ), false );
	asm_or_fail( asm_call( '/check', '{"items":[]}' ) );
	wp_send_json_success();
} );

// Which stories still have to be sent, newest first.
add_action( 'wp_ajax_asm_list', function () {
	global $wpdb;
	asm_guard();
	$limit = max( 0, (int) $_POST['limit'] );
	$sql   = "SELECT ID AS id, REPLACE(post_modified_gmt, ' ', 'T') AS modified FROM {$wpdb->posts}
		WHERE post_type = 'post' AND post_status = 'publish' AND post_password = '' ORDER BY post_date DESC, ID DESC";
	$rows  = $wpdb->get_results( $limit ? $sql . $wpdb->prepare( ' LIMIT %d', $limit ) : $sql );
	$need  = array();
	foreach ( array_chunk( $rows, 5000 ) as $part ) {
		foreach ( $part as $row ) {
			$row->id = (int) $row->id;
		}
		$r    = asm_or_fail( asm_call( '/check', wp_json_encode( array( 'items' => $part ) ) ) );
		$need = array_merge( $need, $r['need'] );
	}
	wp_send_json_success( array( 'total' => count( $rows ), 'need' => $need ) );
} );

/** The photo's file on this server, or '' when it is not there. */
function asm_file( $url ) {
	$up   = wp_get_upload_dir();
	$base = wp_parse_url( $up['baseurl'], PHP_URL_PATH ) . '/';
	$path = rawurldecode( (string) wp_parse_url( $url, PHP_URL_PATH ) );
	if ( 0 !== strpos( $path, $base ) || ! preg_match( '/\.(jpe?g|png|gif|webp)$/i', $path ) ) {
		return '';
	}
	$file = realpath( $up['basedir'] . '/' . substr( $path, strlen( $base ) ) );
	$root = realpath( $up['basedir'] );
	if ( ! $file || ! $root || 0 !== strpos( $file, $root . DIRECTORY_SEPARATOR ) || ! is_file( $file ) ) {
		return '';
	}
	$size = filesize( $file );
	return $size > 0 && $size <= ASM_MAX_PHOTO ? $file : '';
}

// Sends a few stories together with their photos.
add_action( 'wp_ajax_asm_send', function () {
	asm_guard();
	$ids = array_slice( array_filter( array_map( 'intval', explode( ',', wp_unslash( $_POST['ids'] ) ) ) ), 0, 20 );
	$req = new WP_REST_Request( 'GET', '/wp/v2/posts' );
	$req->set_query_params( array(
		'include'  => $ids,
		'per_page' => count( $ids ),
		'_fields'  => 'id,date_gmt,modified_gmt,slug,title,content,categories,featured_media',
	) );
	$res = rest_do_request( $req );
	if ( $res->is_error() ) {
		wp_send_json_error( 'WordPress could not read the stories: ' . $res->as_error()->get_error_message() );
	}
	$posts = array();
	$media = array();
	$cats  = array();
	foreach ( rest_get_server()->response_to_data( $res, false ) as $p ) {
		$posts[ $p['id'] ] = $p;
		$m                 = (int) $p['featured_media'];
		$url               = $m ? wp_get_attachment_url( $m ) : '';
		if ( $url ) {
			$media[] = array(
				'id'         => $m,
				'source_url' => $url,
				'alt_text'   => (string) get_post_meta( $m, '_wp_attachment_image_alt', true ),
				'caption'    => array( 'rendered' => (string) wp_get_attachment_caption( $m ) ),
			);
		}
	}
	foreach ( get_categories( array( 'hide_empty' => false ) ) as $c ) {
		$cats[ $c->term_id ] = $c->slug;
	}
	$out  = array( 'saved' => 0, 'incomplete' => 0, 'failed' => array() );
	$gone = array();
	// The new site saves a story once it has all its photos, and tells which it still needs.
	for ( $round = 0; $posts && $round < 5; $round++ ) {
		$body = wp_json_encode( array(
			'site'        => home_url(),
			'categories'  => (object) $cats,
			'posts'       => array_values( $posts ),
			'media'       => $media,
			'unavailable' => $gone,
		), JSON_INVALID_UTF8_SUBSTITUTE );
		$r = asm_or_fail( asm_call( '/posts', $body ) );
		foreach ( $r['saved'] as $id ) {
			unset( $posts[ $id ] );
			$out['saved']++;
		}
		$out['incomplete'] += count( $r['incomplete'] );
		foreach ( $r['failed'] as $id => $msg ) {
			unset( $posts[ $id ] );
			$out['failed'][ $id ] = $msg;
		}
		foreach ( $r['missing'] as $url ) {
			$file = asm_file( $url );
			$sent = $file ? asm_call( '/photo?url=' . rawurlencode( $url ), file_get_contents( $file ), 'application/octet-stream' ) : null;
			if ( ! $file || ( is_wp_error( $sent ) && in_array( $sent->get_error_data(), array( 413, 422 ), true ) ) ) {
				$gone[] = $url; // not on this server, or not a photo: the story goes without it
			} else {
				asm_or_fail( $sent );
			}
		}
	}
	foreach ( $posts as $id => $p ) {
		$out['failed'][ $id ] = 'photos could not be sent';
	}
	$out['failed'] = (object) $out['failed'];
	wp_send_json_success( $out );
} );

add_action( 'wp_ajax_asm_finish', function () {
	asm_guard();
	asm_or_fail( asm_call( '/finish', '{}' ) );
	wp_send_json_success();
} );

function asm_page() {
	$o = get_option( 'asm_target', array( 'url' => '', 'key' => '' ) );
	?>
	<div class="wrap">
		<h1>Move to new site</h1>
		<p>Copies all published stories with their photos, dates and categories to the new website. <strong>Nothing on this site is changed or deleted.</strong></p>
		<table class="form-table">
			<tr><th><label for="asm-url">New site address</label></th>
				<td><input id="asm-url" class="regular-text" type="url" value="<?php echo esc_attr( $o['url'] ); ?>" placeholder="https://"></td></tr>
			<tr><th><label for="asm-key">Key</label></th>
				<td><input id="asm-key" class="regular-text" type="password" autocomplete="off" placeholder="<?php echo $o['key'] ? 'saved' : ''; ?>"></td></tr>
		</table>
		<p>
			<button class="button" id="asm-trial">Try with the newest 100</button>
			<button class="button button-primary" id="asm-all">Move everything</button>
			<button class="button" id="asm-stop" disabled>Stop</button>
		</p>
		<p>Keep this page open while it runs. You can stop at any time: the next start continues where it stopped, and also sends stories that were added or changed since.</p>
		<progress id="asm-bar" value="0" max="1" style="width:100%;max-width:640px;height:22px"></progress>
		<p id="asm-status" role="status" style="font-size:15px"></p>
		<pre id="asm-log" style="max-width:640px;max-height:260px;overflow:auto;white-space:pre-wrap"></pre>
	</div>
	<script>
	(function () {
		var nonce = <?php echo wp_json_encode( wp_create_nonce( 'asm' ) ); ?>;
		var $ = function (id) { return document.getElementById('asm-' + id); };
		var running = false, stop = false;
		function log(t) { $('log').textContent += t + '\n'; $('log').scrollTop = 1e9; }
		function wait(ms) { return new Promise(function (r) { setTimeout(r, ms); }); }
		async function call(action, data) {
			var r = await fetch(ajaxurl, { method: 'POST', credentials: 'same-origin', body: new URLSearchParams(Object.assign({ action: 'asm_' + action, nonce: nonce }, data)) });
			var text = await r.text(), j;
			try { j = JSON.parse(text); } catch (e) {
				var err = new Error('This server answered ' + r.status + ' without data' + (/verif|captcha|cpguard/i.test(text) ? ' (its security check blocked the request)' : '') + '.');
				err.blocked = r.status === 403 || /verif|captcha|cpguard/i.test(text);
				throw err;
			}
			if (!j || !j.success) throw new Error((j && j.data) || 'Unknown error');
			return j.data;
		}
		async function run(limit) {
			if (running) return;
			running = true; stop = false;
			$('trial').disabled = $('all').disabled = true; $('stop').disabled = false; $('log').textContent = '';
			var saved = 0, noPhoto = 0, failed = 0, done = 0, problem = '';
			try {
				$('status').textContent = 'Connecting…';
				await call('save', { url: $('url').value, key: $('key').value });
				$('key').value = ''; $('key').placeholder = 'saved';
				$('status').textContent = 'Listing the stories…';
				var list = await call('list', { limit: limit }), need = list.need, total = need.length, start = Date.now();
				log(list.total + ' stories here, ' + total + ' to send.');
				$('bar').max = total || 1; $('bar').value = total ? 0 : 1;
				var show = function () {
					var left = done ? Math.ceil((Date.now() - start) / done * (total - done) / 60000) : 0;
					$('bar').value = done;
					$('status').textContent = done + ' of ' + total + ' done' + (done && done < total ? ', about ' + left + ' min left' : '') + (failed ? ', ' + failed + ' failed' : '');
				};
				var lane = async function () {
					while (need.length && !stop) {
						var ids = need.splice(0, 5);
						for (var attempt = 1; ; attempt++) {
							try {
								var r = await call('send', { ids: ids.join(',') });
								saved += r.saved; noPhoto += r.incomplete;
								Object.keys(r.failed).forEach(function (id) { failed++; log('Story ' + id + ': ' + r.failed[id]); });
								break;
							} catch (e) {
								if (e.blocked) { stop = true; problem = e.message; return; }
								if (attempt >= 4 || stop) { failed += ids.length; log('Stories ' + ids.join(', ') + ': ' + e.message); break; }
								await wait(attempt * 5000);
							}
						}
						done += ids.length; show();
						if (failed >= 50 && failed > saved) { stop = true; problem = 'Too many failures.'; return; }
					}
				};
				show();
				await Promise.all([lane(), lane()]);
				if (saved) await call('finish', {});
				$('status').textContent = (problem ? 'Stopped. ' + problem : stop ? 'Stopped. Start again to continue.' : failed ? 'Finished with ' + failed + ' failed. Start again to retry them.' : 'Finished.') + ' ' + saved + ' stories sent' + (noPhoto ? ', ' + noPhoto + ' without a photo that is no longer on this server' : '') + '.';
			} catch (e) { $('status').textContent = 'Stopped. ' + e.message; }
			running = false; $('trial').disabled = $('all').disabled = false; $('stop').disabled = true;
		}
		$('trial').onclick = function () { run(100); };
		$('all').onclick = function () { run(0); };
		$('stop').onclick = function () { stop = true; $('status').textContent = 'Stopping…'; };
		window.addEventListener('beforeunload', function (e) { if (running) e.preventDefault(); });
	})();
	</script>
	<?php
}

register_uninstall_hook( __FILE__, 'asm_uninstall' );
function asm_uninstall() {
	delete_option( 'asm_target' );
}
