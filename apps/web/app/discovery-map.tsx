'use client';
import { useQuery } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
type Pitch = { id: string; name: string; city: string; lat: number; lng: number };
export function DiscoveryMap({ city }: { city: string }) {
  const el = useRef<HTMLDivElement>(null);
  const [error, setError] = useState('');
  const q = useQuery({
    queryKey: ['pitches'],
    queryFn: async () => {
      const r = await fetch('/api/pitches');
      if (!r.ok) throw Error();
      return (await r.json()) as Pitch[];
    },
  });
  useEffect(() => {
    if (!el.current || !q.data) return;
    let disposed = false;
    let map: import('maplibre-gl').Map | undefined;
    const pitches = q.data.filter((p) => city === 'All cities' || p.city === city);
    import('maplibre-gl')
      .then((lib) => {
        if (disposed || !el.current) return;
        const first = pitches[0];
        map = new lib.Map({
          container: el.current,
          center: first ? [first.lng, first.lat] : [0, 0],
          zoom: first ? 11 : 1,
          style: {
            version: 8,
            sources: {
              osm: {
                type: 'raster',
                tiles: ['https://tile.openstreetmap.org/{z}/{x}/{y}.png'],
                tileSize: 256,
                attribution: '© OpenStreetMap contributors',
              },
            },
            layers: [{ id: 'osm', type: 'raster', source: 'osm' }],
          },
        });
        map.addControl(new lib.NavigationControl());
        for (const p of pitches) {
          const label = document.createElement('span');
          label.textContent = p.name;
          new lib.Marker({ color: '#81b936' })
            .setLngLat([p.lng, p.lat])
            .setPopup(new lib.Popup().setDOMContent(label))
            .addTo(map);
        }
      })
      .catch(() => setError('Map unavailable. Pitch list is shown below.'));
    return () => {
      disposed = true;
      map?.remove();
    };
  }, [q.data, city]);
  return (
    <>
      <div className="mapCanvas" ref={el} aria-label="Pitch locations map" />
      {error && <p role="alert">{error}</p>}
      <details>
        <summary>Pitch locations</summary>
        {q.data
          ?.filter((p) => city === 'All cities' || p.city === city)
          .map((p) => (
            <p key={p.id}>
              {p.name} · {p.city}
            </p>
          ))}
      </details>
    </>
  );
}
