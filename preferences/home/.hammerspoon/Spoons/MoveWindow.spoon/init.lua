local obj = {}

-- Metadata
obj.name = "MoveWindow"
obj.version = "1.2"
obj.author = "KT Kang <imkitae@gmail.com>"
obj.homepage = "https://github.com/Hammerspoon/Spoons"
obj.license = "MIT - https://opensource.org/licenses/MIT"

obj.hotkeys = nil

-- 창 frame이 슬롯 frame과 일치하는지 검사. 크기 오차는 터미널 등 앱의 셀 단위 스냅 보정을 흡수한다.
local function matchSlot(f, slot)
  local tolPos = slot.w * 0.02
  local tolSize = slot.w * 0.05
  return math.abs(f.x - slot.x) <= tolPos
     and math.abs(f.y - slot.y) <= tolPos
     and math.abs(f.w - slot.w) <= tolSize
     and math.abs(f.h - slot.h) <= tolSize
end

-- frame이 일치하는 슬롯 번호(1~6), 없으면 nil
local function slotOf(f, slots)
  if not f then return nil end
  for n, slot in ipairs(slots) do
    if matchSlot(f, slot) then return n end
  end
  return nil
end

function obj:bindHotkeys(mapping)
  for _, hotkey in pairs(self.hotkeys or {}) do
    hotkey:delete()
  end

  local actions = {
    prev = function() self:moveWindowToDisplay(-1) end,
    next = function() self:moveWindowToDisplay(1) end,
    up = function() self:arrow("up") end,
    down = function() self:arrow("down") end,
    left = function() self:arrow("left") end,
    right = function() self:arrow("right") end,
    full = function() self:center(1, 1) end,
    center = function() self:center(0.7, 0.75) end,
    small = function() self:small() end,
  }

  -- 매핑에 없는 키는 스킵 (부분 매핑 허용)
  self.hotkeys = {}
  for name, fn in pairs(actions) do
    local m = mapping[name]
    if m then
      self.hotkeys[name] = hs.hotkey.bind(m[1], m[2], fn)
    end
  end

  return self
end

function obj:getWindow()
  local win = hs.window.focusedWindow()
  if not win then
    win = hs.window.orderedWindows()[1]
  end
  if not win then
    hs.alert.show("No focused window")
  end
  return win
end

function obj:moveWindowToDisplay(diff, slot)
  local win = self:getWindow()
  if not win then return self end
  local screens = hs.screen.allScreens()
  local cnt = #screens
  if cnt < 2 then
    hs.alert.show("다른 디스플레이 없음")
    return self
  end

  local focused_screen = win:screen()
  local new_screen
  for i, scr in ipairs(screens) do
    if scr == focused_screen then
      new_screen = screens[((i - 1) + diff) % cnt + 1]
      break
    end
  end
  if not new_screen then return self end

  win:moveToScreen(new_screen, false, true, 0)
  -- slot 지정 시 이동 후 그 디스플레이의 해당 슬롯에 배치한다 (화살표 이동의 디스플레이 넘김)
  if slot then
    win:setFrame(self:slotFrame(new_screen, slot), 0)
  end

  return self
end

function obj:center(wRatio, hRatio)
  local win = self:getWindow()
  if not win then return self end
  local screen = win:screen()

  local screenFrame = screen:fullFrame()
  local screenLowerRight = hs.geometry(
    screenFrame.w * (1 - wRatio) * 0.5,
    screenFrame.h * (1 - hRatio) * 0.5
  )

  local pos = screen:localToAbsolute(screenLowerRight)
  local size = hs.geometry(nil, nil, screenFrame.w * wRatio, screenFrame.h * hRatio)
  win:setFrame(hs.geometry(pos, size), 0)

  return self
end

-- n번 슬롯(1~6, 3x2 그리드. 1~3 위줄, 4~6 아래줄, 각 줄은 왼쪽부터)의 절대 좌표 frame
-- 메뉴바/독을 제외한 실제 사용 영역(screen:frame()) 기준으로 계산한다. setFrame의
-- 좌표 보정 없이 창 frame이 슬롯과 그대로 일치하므로 슬롯 모드 판별이 신뢰 가능하다.
function obj:slotFrame(screen, n)
  local f = screen:frame()
  local col = (n - 1) % 3
  local row = math.floor((n - 1) / 3)
  return hs.geometry(
    f.x + f.w * col / 3,
    f.y + f.h * row / 2,
    f.w / 3,
    f.h / 2
  )
end

function obj:slots(screen)
  local t = {}
  for n = 1, 6 do
    t[n] = self:slotFrame(screen, n)
  end
  return t
end

-- 포커스 창이 6슬롯 모드면 슬롯 번호(1~6), 아니면 nil. slots는 arrow에서 미리 계산해 전달받는다.
function obj:currentSlot(win, slots)
  return slotOf(win:frame(), slots or self:slots(win:screen()))
end

-- 다른 창 중 슬롯 frame에 딱 맞게 놓인 것을 점유로 계산. 정렬돼 있지 않은 큰 창(터미널 등)이나
-- 배치 후 크기를 변경한 창은 빈 슬롯으로 취급한다.
-- hs.window.filter는 첫 접근 시 전체 윈도우 캐시/옵저버 구성 때문에 수백 ms 걸리므로
-- 매 호출이 저렴한 hs.window.orderedWindows()를 쓴다 (현재 스페이스의 보이는 창만 반환).
function obj:occupiedSlots(win, slots)
  slots = slots or self:slots(win:screen())
  local screen = win:screen()
  local occupied = {}
  for _, w in ipairs(hs.window.orderedWindows()) do
    if w ~= win and w:screen() == screen then
      local n = slotOf(w:frame(), slots)
      if n then
        occupied[n] = true
      end
    end
  end
  return occupied
end

-- 슬롯 모드가 아닌 창을 창 중심좌표(앵커)와 가장 가까운 빈 슬롯에 진입시킨다.
-- 입력 방향 쪽(←이면 창 중심보다 왼쪽) 슬롯을 우선하고, 우선 방향이 꽉 차 있으면
-- 나머지 빈 슬롯 중 가장 가까운 곳으로. 창 중심과 같은 x에 놓인 중앙 컬럼 슬롯은
-- 양쪽 방향 모두의 후보다. 동거리는 창 중심 y가 화면 절반 위면 위줄, 아니면 아래줄,
-- 그래도 같으면 낮은 슬롯 번호로 결정해 항상 같은 결과를 낸다.
function obj:enterSlot(win, dir, slots)
  local occupied = self:occupiedSlots(win, slots)
  local f = win:frame()
  if not f then return self end
  local wx, wy = f.x + f.w / 2, f.y + f.h / 2
  local screenFrame = win:screen():frame()
  local preferTop = wy <= screenFrame.y + screenFrame.h / 2

  -- 슬롯 중심과의 거리를 미리 계산해 정렬 비교 중 재계산을 피한다
  local dists = {}
  for n, s in ipairs(slots) do
    local dx = s.x + s.w / 2 - wx
    local dy = s.y + s.h / 2 - wy
    dists[n] = dx * dx + dy * dy
  end

  local function better(a, b)
    if dists[a] ~= dists[b] then return dists[a] < dists[b] end
    local pa, pb = (a <= 3) == preferTop, (b <= 3) == preferTop
    if pa ~= pb then return pa end
    return a < b
  end

  local preferred, others = {}, {}
  for n = 1, 6 do
    if not occupied[n] then
      local dx = slots[n].x + slots[n].w / 2 - wx
      if (dir == "left" and dx <= 0) or (dir == "right" and dx >= 0) then
        table.insert(preferred, n)
      else
        table.insert(others, n)
      end
    end
  end

  table.sort(preferred, better)
  table.sort(others, better)

  local n = preferred[1] or others[1]
  if not n then
    hs.alert.show("빈 슬롯 없음 (1~6 모두 사용 중)")
    return self
  end
  win:setFrame(slots[n], 0)
  return self
end

-- 화살표 방향 통합 제어.
-- 슬롯 모드가 아닌 창은 좌우면 가장 가까운 빈 슬롯으로 진입(enterSlot),
-- 상하면 기존 디스플레이 이동과 동일하게 크기를 유지한 채 타 디스플레이로 이동한다.
-- 슬롯 모드 창은 좌우면 행 우선 순회(1→2→…→6→1)로 다음 빈 슬롯으로 이동하고,
-- 상하면 같은 칸의 반대 줄(1↔4, 2↔5, 3↔6)로 이동한다. 반대 줄이 벽이거나 점유 중이면
-- 타 디스플레이의 같은 슬롯으로 이동한다(기존 디스플레이 이동과 동일한 순서).
function obj:arrow(dir)
  local win = self:getWindow()
  if not win then return self end

  -- 슬롯 계산은 화살표 처리당 한 번만 하고 하위 함수로 전달한다
  local slots = self:slots(win:screen())
  local slot = self:currentSlot(win, slots)

  if not slot then
    if dir == "up" or dir == "down" then
      return self:moveWindowToDisplay(dir == "up" and -1 or 1)
    end
    return self:enterSlot(win, dir, slots)
  end

  local occupied = self:occupiedSlots(win, slots)

  if dir == "left" or dir == "right" then
    local step = dir == "right" and 1 or -1
    -- 자기 슬롯 외 5개만 검사. 5개 모두 점유 중이면 빈 슬롯이 없는 것.
    for i = 1, 5 do
      local n = ((slot - 1 + step * i) % 6) + 1
      if not occupied[n] then
        win:setFrame(slots[n], 0)
        return self
      end
    end
    hs.alert.show("빈 슬롯 없음 (1~6 모두 사용 중)")
    return self
  end

  -- 상하: 반대 줄 목표. 벽(위줄에서 up, 아래줄에서 down)이면 목표 없음
  local target
  if dir == "down" and slot <= 3 then
    target = slot + 3
  elseif dir == "up" and slot > 3 then
    target = slot - 3
  end

  if target and not occupied[target] then
    win:setFrame(slots[target], 0)
    return self
  end

  return self:moveWindowToDisplay(dir == "up" and -1 or 1, slot)
end

function obj:small()
  local win = self:getWindow()
  if not win then return self end
  local screen = win:screen()

  local screenFrame = screen:fullFrame()
  local screenLowerLeft = hs.geometry(0, screenFrame.h)
  local sizeRatio = hs.geometry(0.4, 0.3)

  local pos = screen:localToAbsolute(screenLowerLeft * (hs.geometry(1, 1) - sizeRatio))
  local size = screenFrame * sizeRatio
  win:setFrameInScreenBounds(hs.geometry(pos, size), 0)

  return self
end

return obj
