START TRANSACTION;

DELETE sd
FROM setmeal_dish sd
JOIN setmeal s ON s.id = sd.setmeal_id
WHERE s.name IN ('活力单人餐', '川味双人餐', '家庭欢享餐');

DELETE FROM setmeal
WHERE name IN ('活力单人餐', '川味双人餐', '家庭欢享餐');

DELETE df
FROM dish_flavor df
JOIN dish d ON d.id = df.dish_id
WHERE d.name IN (
  '红烧牛肉面', '扬州炒饭', '麻婆豆腐饭', '水煮牛肉', '宫保鸡丁',
  '蒜香鸡翅', '冰鲜酸梅汤', '金丝南瓜饼', '东北珍珠米饭', '凉拌黄瓜'
);

DELETE FROM dish
WHERE name IN (
  '红烧牛肉面', '扬州炒饭', '麻婆豆腐饭', '水煮牛肉', '宫保鸡丁',
  '蒜香鸡翅', '冰鲜酸梅汤', '金丝南瓜饼', '东北珍珠米饭', '凉拌黄瓜'
);

DELETE FROM category
WHERE name IN ('经典面饭', '川味招牌', '小吃饮品', '精选套餐');

INSERT INTO category (`type`, `name`, `sort`, `status`, `create_time`, `update_time`)
VALUES
  (1, '经典面饭', 10, 1, NOW(), NOW()),
  (1, '川味招牌', 20, 1, NOW(), NOW()),
  (1, '小吃饮品', 30, 1, NOW(), NOW()),
  (2, '精选套餐', 40, 1, NOW(), NOW());

SET @cat_classic = (SELECT id FROM category WHERE name = '经典面饭' LIMIT 1);
SET @cat_spicy = (SELECT id FROM category WHERE name = '川味招牌' LIMIT 1);
SET @cat_snack = (SELECT id FROM category WHERE name = '小吃饮品' LIMIT 1);
SET @cat_setmeal = (SELECT id FROM category WHERE name = '精选套餐' LIMIT 1);

INSERT INTO dish (`name`, `category_id`, `price`, `image`, `description`, `status`, `create_time`, `update_time`)
VALUES
  ('红烧牛肉面', @cat_classic, 26.00, '/uploads/demo/classic-noodle.svg', '牛肉软烂入味，面条筋道顺滑。', 1, NOW(), NOW()),
  ('扬州炒饭', @cat_classic, 22.00, '/uploads/demo/classic-noodle.svg', '蛋香浓郁，粒粒分明，适合工作日快餐。', 1, NOW(), NOW()),
  ('麻婆豆腐饭', @cat_classic, 24.00, '/uploads/demo/classic-noodle.svg', '豆腐嫩滑，酱香浓郁，下饭十足。', 1, NOW(), NOW()),
  ('水煮牛肉', @cat_spicy, 38.00, '/uploads/demo/spicy-signature.svg', '麻辣鲜香，牛肉片嫩，川味经典。', 1, NOW(), NOW()),
  ('宫保鸡丁', @cat_spicy, 32.00, '/uploads/demo/spicy-signature.svg', '鸡丁酥嫩，花生香脆，微甜微辣。', 1, NOW(), NOW()),
  ('蒜香鸡翅', @cat_snack, 18.00, '/uploads/demo/snack-drink.svg', '外皮焦香，蒜香突出，适合搭配主食。', 1, NOW(), NOW()),
  ('冰鲜酸梅汤', @cat_snack, 8.00, '/uploads/demo/snack-drink.svg', '酸甜解腻，适合作为套餐饮品。', 1, NOW(), NOW()),
  ('金丝南瓜饼', @cat_snack, 12.00, '/uploads/demo/snack-drink.svg', '外酥里糯，甜口小点心。', 1, NOW(), NOW()),
  ('东北珍珠米饭', @cat_classic, 3.00, '/uploads/demo/rice-side.svg', '颗粒饱满，适合作为热菜搭配。', 1, NOW(), NOW()),
  ('凉拌黄瓜', @cat_snack, 10.00, '/uploads/demo/rice-side.svg', '清爽开胃，适合作为佐餐凉菜。', 1, NOW(), NOW());

SET @dish_noodle = (SELECT id FROM dish WHERE name = '红烧牛肉面' LIMIT 1);
SET @dish_fried_rice = (SELECT id FROM dish WHERE name = '扬州炒饭' LIMIT 1);
SET @dish_mapo_rice = (SELECT id FROM dish WHERE name = '麻婆豆腐饭' LIMIT 1);
SET @dish_boiled_beef = (SELECT id FROM dish WHERE name = '水煮牛肉' LIMIT 1);
SET @dish_kungpao = (SELECT id FROM dish WHERE name = '宫保鸡丁' LIMIT 1);
SET @dish_wings = (SELECT id FROM dish WHERE name = '蒜香鸡翅' LIMIT 1);
SET @dish_plum = (SELECT id FROM dish WHERE name = '冰鲜酸梅汤' LIMIT 1);
SET @dish_pumpkin = (SELECT id FROM dish WHERE name = '金丝南瓜饼' LIMIT 1);
SET @dish_rice = (SELECT id FROM dish WHERE name = '东北珍珠米饭' LIMIT 1);
SET @dish_cucumber = (SELECT id FROM dish WHERE name = '凉拌黄瓜' LIMIT 1);

INSERT INTO dish_flavor (`dish_id`, `name`, `value`)
VALUES
  (@dish_noodle, '加料', '加面,加蛋,加青菜'),
  (@dish_fried_rice, '份量', '标准,加大'),
  (@dish_mapo_rice, '辣度', '微辣,中辣,特辣'),
  (@dish_boiled_beef, '辣度', '微辣,中辣,重辣'),
  (@dish_kungpao, '辣度', '不辣,微辣,中辣'),
  (@dish_wings, '口味', '原味,香辣,黑椒'),
  (@dish_plum, '温度', '去冰,少冰,常温');

INSERT INTO setmeal (`category_id`, `name`, `price`, `status`, `description`, `image`, `create_time`, `update_time`)
VALUES
  (@cat_setmeal, '活力单人餐', 39.80, 1, '红烧牛肉面 + 蒜香鸡翅 + 冰鲜酸梅汤，适合午间快速就餐。', '/uploads/demo/setmeal-solo.svg', NOW(), NOW()),
  (@cat_setmeal, '川味双人餐', 88.00, 1, '水煮牛肉 + 宫保鸡丁 + 两份米饭 + 两杯酸梅汤。', '/uploads/demo/setmeal-double.svg', NOW(), NOW()),
  (@cat_setmeal, '家庭欢享餐', 128.00, 1, '两份主食搭配热菜、小吃与饮品，适合 3-4 人分享。', '/uploads/demo/setmeal-family.svg', NOW(), NOW());

SET @setmeal_solo = (SELECT id FROM setmeal WHERE name = '活力单人餐' LIMIT 1);
SET @setmeal_double = (SELECT id FROM setmeal WHERE name = '川味双人餐' LIMIT 1);
SET @setmeal_family = (SELECT id FROM setmeal WHERE name = '家庭欢享餐' LIMIT 1);

INSERT INTO setmeal_dish (`setmeal_id`, `dish_id`, `name`, `price`, `copies`)
VALUES
  (@setmeal_solo, @dish_noodle, '红烧牛肉面', 26.00, 1),
  (@setmeal_solo, @dish_wings, '蒜香鸡翅', 18.00, 1),
  (@setmeal_solo, @dish_plum, '冰鲜酸梅汤', 8.00, 1),
  (@setmeal_double, @dish_boiled_beef, '水煮牛肉', 38.00, 1),
  (@setmeal_double, @dish_kungpao, '宫保鸡丁', 32.00, 1),
  (@setmeal_double, @dish_rice, '东北珍珠米饭', 3.00, 2),
  (@setmeal_double, @dish_plum, '冰鲜酸梅汤', 8.00, 2),
  (@setmeal_family, @dish_noodle, '红烧牛肉面', 26.00, 2),
  (@setmeal_family, @dish_boiled_beef, '水煮牛肉', 38.00, 1),
  (@setmeal_family, @dish_wings, '蒜香鸡翅', 18.00, 1),
  (@setmeal_family, @dish_pumpkin, '金丝南瓜饼', 12.00, 2),
  (@setmeal_family, @dish_plum, '冰鲜酸梅汤', 8.00, 3),
  (@setmeal_family, @dish_cucumber, '凉拌黄瓜', 10.00, 1);

COMMIT;
