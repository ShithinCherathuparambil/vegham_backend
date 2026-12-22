"use client";

import { useEffect, useRef, useState } from "react";
import { Crosshair, MapPin } from "lucide-react";

interface LocationPickerProps {
  latitude: string;
  longitude: string;
  onChange: (lat: string, lng: string) => void;
}

export function LocationPicker({ latitude, longitude, onChange }: LocationPickerProps) {
  const [mapOpen, setMapOpen] = useState(false);
  const [locating, setLocating] = useState(false);
  const [gpsError, setGpsError] = useState<string | null>(null);

  function captureGps() {
    if (!navigator.geolocation) {
      setGpsError("Geolocation is not supported by this browser.");
      return;
    }
    setGpsError(null);
    setLocating(true);
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        onChange(pos.coords.latitude.toFixed(6), pos.coords.longitude.toFixed(6));
        setLocating(false);
      },
      (err) => {
        setGpsError(err.message || "Unable to fetch current location.");
        setLocating(false);
      },
      { enableHighAccuracy: true, timeout: 10000 }
    );
  }

  return (
    <div className="space-y-2">
      <div className="grid grid-cols-2 gap-3">
        <input
          type="number"
          step="any"
          placeholder="Latitude"
          required
          value={latitude}
          onChange={(e) => onChange(e.target.value, longitude)}
          className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
        />
        <input
          type="number"
          step="any"
          placeholder="Longitude"
          required
          value={longitude}
          onChange={(e) => onChange(latitude, e.target.value)}
          className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
        />
      </div>

      <div className="flex flex-wrap gap-2">
        <button
          type="button"
          onClick={captureGps}
          disabled={locating}
          className="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl border border-[#101713]/20 bg-white px-3 text-xs font-medium text-[#101713] hover:bg-[#F7F8EF] disabled:opacity-60"
        >
          <Crosshair className="h-3.5 w-3.5" />
          {locating ? "Capturing GPS..." : "Capture GPS"}
        </button>
        <button
          type="button"
          onClick={() => setMapOpen(true)}
          className="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl bg-[#D4FF32] px-3 text-xs font-semibold text-[#101713] hover:bg-[#D4FF32]/90"
        >
          <MapPin className="h-3.5 w-3.5" />
          Pick on Map
        </button>
      </div>

      {gpsError && <p className="text-xs text-[#C73535]">{gpsError}</p>}

      {mapOpen && (
        <OsmMapModal
          initialLat={Number(latitude) || 11.145}
          initialLng={Number(longitude) || 75.964}
          onSelect={(lat, lng) => {
            onChange(lat.toFixed(6), lng.toFixed(6));
            setMapOpen(false);
          }}
          onClose={() => setMapOpen(false)}
        />
      )}
    </div>
  );
}

function OsmMapModal({
  initialLat,
  initialLng,
  onSelect,
  onClose,
}: {
  initialLat: number;
  initialLng: number;
  onSelect: (lat: number, lng: number) => void;
  onClose: () => void;
}) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const [picked, setPicked] = useState({ lat: initialLat, lng: initialLng });

  useEffect(() => {
    let mapInstance: unknown = null;
    let cancelled = false;

    async function init() {
      if (!document.getElementById("leaflet-css")) {
        const link = document.createElement("link");
        link.id = "leaflet-css";
        link.rel = "stylesheet";
        link.href = "https://unpkg.com/leaflet@1.9.4/dist/leaflet.css";
        document.head.appendChild(link);
      }

      if (!(window as unknown as { L?: unknown }).L) {
        await new Promise<void>((resolve, reject) => {
          const script = document.createElement("script");
          script.src = "https://unpkg.com/leaflet@1.9.4/dist/leaflet.js";
          script.onload = () => resolve();
          script.onerror = () => reject(new Error("Failed to load Leaflet"));
          document.head.appendChild(script);
        });
      }

      if (cancelled || !containerRef.current) return;
      const L = (window as unknown as { L: any }).L;
      const map = L.map(containerRef.current).setView([initialLat, initialLng], 15);
      mapInstance = map;

      L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
        attribution: "&copy; OpenStreetMap contributors",
      }).addTo(map);

      const marker = L.marker([initialLat, initialLng], { draggable: true }).addTo(map);
      marker.on("dragend", () => {
        const pos = marker.getLatLng();
        setPicked({ lat: pos.lat, lng: pos.lng });
      });

      map.on("click", (e: { latlng: { lat: number; lng: number } }) => {
        marker.setLatLng(e.latlng);
        setPicked({ lat: e.latlng.lat, lng: e.latlng.lng });
      });
    }

    init().catch(() => null);
    return () => {
      cancelled = true;
      if (mapInstance && typeof (mapInstance as { remove: () => void }).remove === "function") {
        (mapInstance as { remove: () => void }).remove();
      }
    };
  }, [initialLat, initialLng]);

  return (
    <div className="fixed inset-0 z-[60] flex items-center justify-center bg-black/60 p-4">
      <div className="w-full max-w-2xl rounded-2xl bg-white p-4 shadow-xl space-y-3">
        <div className="flex items-center justify-between">
          <div>
            <h3 className="text-base font-bold text-[#101713]">Pick Shop Location</h3>
            <p className="text-xs text-[#68776D]">
              Click anywhere on the map or drag the pin · {picked.lat.toFixed(6)}, {picked.lng.toFixed(6)}
            </p>
          </div>
          <button type="button" onClick={onClose} className="text-sm text-[#68776D] hover:text-[#101713]">
            Close
          </button>
        </div>

        <div ref={containerRef} className="h-80 w-full rounded-xl border border-[#101713]/15 overflow-hidden" />

        <div className="flex justify-end gap-2">
          <button type="button" onClick={onClose} className="min-h-[40px] rounded-xl border px-4 text-sm">
            Cancel
          </button>
          <button
            type="button"
            onClick={() => onSelect(picked.lat, picked.lng)}
            className="min-h-[40px] rounded-xl bg-[#06291E] px-4 text-sm font-semibold text-[#D4FF32]"
          >
            Use This Location
          </button>
        </div>
      </div>
    </div>
  );
}
