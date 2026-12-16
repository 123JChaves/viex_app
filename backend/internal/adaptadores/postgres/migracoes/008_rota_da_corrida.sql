-- Desenho da rota (encoded polyline do Google) para mostrar no mapa.
-- Vazio nas corridas antigas e quando a rota é estimada em linha reta.
ALTER TABLE corridas ADD COLUMN polilinha TEXT NOT NULL DEFAULT '';
