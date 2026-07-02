/**
 * api.ts — Dynamic backend base URL
 *
 * Menggunakan hostname yang sama dengan frontend agar bisa diakses
 * dari jaringan mana pun (Tailscale, LAN, localhost, dll.)
 * tanpa perlu hardcode IP.
 */
export const API_BASE = `${window.location.protocol}//${window.location.hostname}:8080/api/v1`;
