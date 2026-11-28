-- 000004_add_room_display_order: Thêm cột vị trí hiển thị phòng trong sơ đồ 2D

ALTER TABLE rooms
  ADD COLUMN display_order INTEGER;
