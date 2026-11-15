<template>
  <div class="page">
    <!-- 顶部 -->
    <header class="hd">
      <div class="hd-brand">B</div>
      <div class="hd-text">
        <div class="hd-title">一键换机工具</div>
        <div class="hd-sub">
          备份目录固定为 <code>{{ backupDir }}</code>
        </div>
      </div>
      <span class="hd-badge">v1.0 · Wails</span>
    </header>

    <!-- Tab 切换 -->
    <el-tabs v-model="activeTab" class="main-tabs" stretch>
      <!-- ============ 计划任务 ============ -->
      <el-tab-pane name="tasks">
        <template #label>
          <span class="tab-label">
            <el-icon class="tab-ico"><IconClock /></el-icon>计划任务
          </span>
        </template>

        <main class="main">
          <!-- 备份 -->
          <section class="pane">
            <div class="pane-hd">
              <span class="ico backup-ico">
                <el-icon><IconDownload /></el-icon>
              </span>
              <div>
                <div class="pane-title">备份</div>
                <div class="pane-desc">导出分组下全部任务到固定目录</div>
              </div>
            </div>

            <div class="field">
              <label>备份组</label>
              <div class="fixed-group">
                <code class="grp-name">my_task</code>
                <span class="grp-tip">固定备份该组下的全部任务</span>
              </div>
              <div class="group-overview" v-if="allGroups.length > 0">
                <span class="grp-ov-hd">所有任务分组：</span>
                <span
                  v-for="g in allGroups"
                  :key="g.name"
                  class="grp-ov-tag"
                  :class="{ 'is-current': g.name === FIXED_BACKUP_GROUP }"
                >
                  {{ g.name }} <em>({{ g.taskCount }})</em>
                  <i v-if="g.name !== FIXED_BACKUP_GROUP" class="grp-ov-skip">已忽略</i>
                </span>
                <span
                  v-if="!allGroups.find((g) => g.name === FIXED_BACKUP_GROUP)"
                  class="grp-ov-warn"
                >
                  ⚠ my_task 当前不在注册表里，会备份失败
                </span>
              </div>
            </div>

            <el-button
              type="primary"
              size="large"
              class="big-btn"
              :loading="backingUp"
              @click="doBackup"
            >
              <el-icon class="btn-ico"><IconDownload /></el-icon>开始备份
            </el-button>

            <transition name="fade">
              <div v-if="backupMsg" class="result" :class="backupOK ? 'ok' : 'err'">
                {{ backupMsg }}
                <div v-if="backupErrors.length" class="err-detail">
                  <div v-for="(e, i) in backupErrors" :key="i" class="err-line">{{ e }}</div>
                </div>
                <div v-if="backupPathLost.length" class="err-detail">
                  <div class="path-hd">失效路径（本机已不存在）：</div>
                  <div
                    v-for="(p, i) in backupPathLost"
                    :key="i"
                    class="err-line path-bad"
                  >
                    {{ p }}
                  </div>
                </div>
              </div>
            </transition>
          </section>

          <!-- 还原 -->
          <section class="pane">
            <div class="pane-hd">
              <span class="ico restore-ico">
                <el-icon><IconUpload /></el-icon>
              </span>
              <div>
                <div class="pane-title">还原</div>
                <div class="pane-desc">把当前唯一一份 my_task 备份恢复到本机</div>
              </div>
            </div>

            <div class="fixed-group" v-if="backups.length > 0">
              <code class="grp-name">{{ backups[0].group }}</code>
              <span class="grp-tip">
                最新：{{ backups[0].modTime }} · {{ backups[0].xmlCount }} 个任务
              </span>
            </div>
            <div class="tip" v-else-if="!loadingBackups">
              {{ backupDir }} 下暂无备份，请先备份
            </div>

            <el-button
              type="success"
              size="large"
              class="big-btn"
              :loading="restoring"
              :disabled="!restoreGroup"
              @click="doRestore"
            >
              <el-icon class="btn-ico"><IconUpload /></el-icon>开始还原
            </el-button>

            <div v-if="!isAdmin" class="admin-warn">
              未检测到管理员权限，还原会失败。请右键程序 → 以管理员身份运行
            </div>

            <transition name="fade">
              <div v-if="restoreMsg" class="result" :class="restoreOK ? 'ok' : 'err'">
                {{ restoreMsg }}
                <div v-if="restoreErrors.length" class="err-detail">
                  <div
                    v-for="(e, i) in restoreErrors"
                    :key="i"
                    class="err-line"
                  >
                    {{ e }}
                  </div>
                </div>
                <div v-if="restorePathFixed.length" class="err-detail">
                  <div class="path-hd">已自动改写路径：</div>
                  <div
                    v-for="(p, i) in restorePathFixed"
                    :key="'f' + i"
                    class="err-line path-ok"
                  >
                    {{ p }}
                  </div>
                </div>
                <div v-if="restorePathLost.length" class="err-detail">
                  <div class="path-hd">缺失路径（任务注册了但会跑不起来）：</div>
                  <div
                    v-for="(p, i) in restorePathLost"
                    :key="'l' + i"
                    class="err-line path-bad"
                  >
                    {{ p }}
                  </div>
                </div>
              </div>
            </transition>
          </section>
        </main>
      </el-tab-pane>

      <!-- ============ 主目录配置 ============ -->
      <el-tab-pane name="home">
        <template #label>
          <span class="tab-label">
            <el-icon class="tab-ico"><IconHome /></el-icon>主目录配置
          </span>
        </template>

        <main class="main main-home">
          <!-- 左栏：详情 + 备份 -->
          <div class="col-left">
            <!-- 详情 -->
            <section class="info-card">
              <div class="info-row">
                <span class="info-key">当前用户</span>
                <span class="info-val">{{ homeInfo.username || '—' }}</span>
              </div>
              <div class="info-row">
                <span class="info-key">主目录</span>
                <span class="info-val mono">{{ homeInfo.homePath || '—' }}</span>
              </div>
              <div class="info-row">
                <span class="info-key">备份根</span>
                <span class="info-val mono">
                  {{ backupDir }}\home_{{ homeInfo.username }}
                </span>
              </div>
              <div class="info-tip">
                备份范围：
                <ul class="info-list">
                  <li><b>dotfiles</b>：顶层点开头文件（.gitconfig、.gitignore、.bashrc 等）</li>
                  <li><b>ssh</b>：.ssh 整个目录（含子目录）</li>
                  <li><b>maven</b>：~/.m2/settings.xml、toolchains.xml</li>
                  <li><b>gradle</b>：~/.gradle/gradle.properties、init.gradle*、init.d/*.gradle*</li>
                </ul>
                .vscode、.git、.npm 等点开头目录默认排除。
              </div>
            </section>

            <!-- 备份 -->
            <section class="pane">
              <div class="pane-hd">
                <span class="ico backup-ico">
                  <el-icon><IconDownload /></el-icon>
                </span>
                <div>
                  <div class="pane-title">备份</div>
                  <div class="pane-desc">打包当前主目录的个人点文件与 .ssh</div>
                </div>
              </div>

              <el-button
                type="primary"
                size="large"
                class="big-btn"
                :loading="homeBackingUp"
                @click="doHomeBackup"
              >
                <el-icon class="btn-ico"><IconDownload /></el-icon>开始备份
              </el-button>

              <transition name="fade">
                <div
                  v-if="homeBackupMsg"
                  class="result"
                  :class="homeBackupOK ? 'ok' : 'err'"
                >
                  {{ homeBackupMsg }}
                  <div v-if="homeBackupErrors.length" class="err-detail">
                    <div class="path-hd">失败：</div>
                    <div
                      v-for="(e, i) in homeBackupErrors"
                      :key="'e' + i"
                      class="err-line path-bad"
                    >
                      {{ e }}
                    </div>
                  </div>
                  <div v-if="homeBackupSkipped.length" class="err-detail">
                    <div class="path-hd">跳过：</div>
                    <div
                      v-for="(s, i) in homeBackupSkipped"
                      :key="'s' + i"
                      class="err-line"
                    >
                      {{ s }}
                    </div>
                  </div>
                </div>
              </transition>
            </section>
          </div>

          <!-- 右栏：还原 -->
          <section class="pane">
            <div class="pane-hd">
              <span class="ico restore-ico">
                <el-icon><IconUpload /></el-icon>
              </span>
              <div>
                <div class="pane-title">还原</div>
                <div class="pane-desc">从备份恢复 dotfiles 与 .ssh 到当前主目录</div>
              </div>
            </div>

            <div class="field">
              <label>当前备份</label>
              <div class="fixed-group" v-if="homeBackups.length > 0">
                <code class="grp-name">home_{{ homeBackups[0].username }}</code>
                <span class="grp-tip">
                  {{ homeBackups[0].modTime }} ·
                  dotfiles {{ homeBackups[0].dotfileCount }} ·
                  ssh {{ homeBackups[0].sshFileCount }} ·
                  maven {{ homeBackups[0].mavenFileCount }} ·
                  gradle {{ homeBackups[0].gradleFileCount }}
                </span>
              </div>
              <div class="tip" v-else-if="!loadingHomeBackups">
                {{ backupDir }}\home_* 下暂无备份，请先备份
              </div>
            </div>

            <el-button
              type="success"
              size="large"
              class="big-btn"
              :loading="homeRestoring"
              :disabled="!homeRestoreDir"
              @click="doHomeRestore"
            >
              <el-icon class="btn-ico"><IconUpload /></el-icon>开始还原
            </el-button>

            <transition name="fade">
              <div
                v-if="homeRestoreMsg"
                class="result"
                :class="homeRestoreOK ? 'ok' : 'err'"
              >
                {{ homeRestoreMsg }}
                <div v-if="homeRestoreCreated.length" class="err-detail">
                  <div class="path-hd">新建（{n}）：</div>
                  <div
                    v-for="(c, i) in homeRestoreCreated"
                    :key="'c' + i"
                    class="err-line"
                  >
                    {{ c }}
                  </div>
                </div>
                <div v-if="homeRestoreOverwritten.length" class="err-detail">
                  <div class="path-hd">覆盖（{n}）：</div>
                  <div
                    v-for="(o, i) in homeRestoreOverwritten"
                    :key="'o' + i"
                    class="err-line path-ok"
                  >
                    {{ o }}
                  </div>
                </div>
                <div v-if="homeRestoreErrors.length" class="err-detail">
                  <div class="path-hd">失败：</div>
                  <div
                    v-for="(e, i) in homeRestoreErrors"
                    :key="'er' + i"
                    class="err-line path-bad"
                  >
                    {{ e }}
                  </div>
                </div>
              </div>
            </transition>
          </section>
        </main>
      </el-tab-pane>

      <!-- ============ 程序目录（tar 快速打包）============ -->
      <el-tab-pane name="programs">
        <template #label>
          <span class="tab-label">
            <el-icon class="tab-ico"><IconBox /></el-icon>程序目录
          </span>
        </template>

        <main class="main main-programs">
          <!-- 左栏：详情 + 备份 -->
          <div class="col-left">
            <!-- 详情 -->
            <section class="info-card">
              <div class="info-row" v-for="s in programSources" :key="s.leaf">
                <span class="info-key">
                  源目录
                  <el-tag v-if="!s.exists" size="small" type="danger" effect="plain">不存在</el-tag>
                </span>
                <span class="info-val mono">{{ s.dir }}</span>
              </div>
              <div class="info-row" v-if="!programSources.length">
                <span class="info-key">源目录</span>
                <span class="info-val">未配置</span>
              </div>
              <div class="info-row">
                <span class="info-key">备份根</span>
                <span class="info-val mono">{{ backupDir }}\&lt;目录名&gt;\</span>
              </div>
              <div class="info-row">
                <span class="info-key">归档名</span>
                <span class="info-val mono">&lt;目录名&gt;_YYYYMMDD_HHMMSS.tar</span>
              </div>
              <div class="info-tip">
                每个源目录各打一个 <code>tar.exe</code> 归档（Win10 1803+ 自带 bsdtar），
                无压缩，速度优先。每个目录每次备份只保留一份，按时间戳命名。
              </div>
            </section>

            <!-- 备份 -->
            <section class="pane">
              <div class="pane-hd">
                <span class="ico backup-ico">
                  <el-icon><IconBox /></el-icon>
                </span>
                <div>
                  <div class="pane-title">打包</div>
                  <div class="pane-desc">
                    把 {{ programSources.length }} 个程序目录各打一个 .tar 归档
                  </div>
                </div>
              </div>

              <el-button
                type="primary"
                size="large"
                class="big-btn"
                :loading="programsChecking || programsBackingUp"
                @click="doProgramsBackup()"
              >
                <el-icon class="btn-ico"><IconDownload /></el-icon>
                {{ programsChecking ? '检测进程中…' : '开始打包' }}
              </el-button>

              <transition name="fade">
                <div
                  v-if="programsBackupMsg"
                  class="result"
                  :class="programsBackupOK ? 'ok' : 'err'"
                >
                  {{ programsBackupMsg }}
                  <div v-if="programsBackupResults.length" class="err-detail">
                    <div class="path-hd">各目录结果：</div>
                    <div
                      v-for="(r, i) in programsBackupResults"
                      :key="'br' + i"
                      class="path-line"
                      :class="{ 'path-bad': !r.ok }"
                    >
                      {{ r.sourceDir }} →
                      {{ r.ok ? `${humanSize(r.size)} · ${r.duration}` : r.message }}
                    </div>
                  </div>
                  <div v-if="programsBackupErrors.length" class="err-detail">
                    <div class="path-hd">错误详情：</div>
                    <div
                      v-for="(e, i) in programsBackupErrors"
                      :key="i"
                      class="err-line path-bad"
                    >
                      {{ e }}
                    </div>
                  </div>
                </div>
              </transition>
            </section>
          </div>

          <!-- 右栏：还原 -->
          <section class="pane">
            <div class="pane-hd">
              <span class="ico restore-ico">
                <el-icon><IconUpload /></el-icon>
              </span>
              <div>
                <div class="pane-title">还原</div>
                <div class="pane-desc">把选中的归档解压到目标盘符的同名目录</div>
              </div>
            </div>

            <div class="field">
              <label>
                当前备份
                <span class="lbl-hint">每个源目录各一份，选中哪个就还原哪个</span>
              </label>
              <div v-if="programArchiveGroups.length > 0" class="archive-picker">
                <div v-for="g in programArchiveGroups" :key="g.leaf" class="archive-group">
                  <div class="grp-name mono">{{ g.sourceDir }}</div>
                  <label
                    v-for="it in g.items"
                    :key="it.path"
                    class="drive-item"
                    :class="{ 'is-checked': programsRestorePath === it.path }"
                  >
                    <el-radio v-model="programsRestorePath" :value="it.path">
                      <span class="mono">{{ it.filename }}</span>
                      <span class="grp-tip">
                        {{ it.modTime }} · {{ humanSize(it.size) }}
                      </span>
                    </el-radio>
                  </label>
                </div>
              </div>
              <div class="tip" v-else-if="!loadingProgramBackups">
                {{ backupDir }}\ 下暂无归档，请先打包
              </div>
            </div>

            <!-- 目标盘符选择：源机 E 盘在新机器上可能不存在，必须能改 -->
            <div class="field">
              <label>
                还原到哪个盘
                <span class="lbl-hint">只列本地固定盘（不含 C 盘）</span>
              </label>

              <div v-if="programDrives.length" class="drive-list">
                <label
                  v-for="d in programDrives"
                  :key="d.letter"
                  class="drive-item"
                  :class="{
                    'is-checked': programTargetDrive === d.letter,
                    'is-bad': d.note && d.note.indexOf('剩余空间不足') === 0,
                  }"
                >
                  <el-radio v-model="programTargetDrive" :value="d.letter">
                    <span class="drive-letter">{{ d.letter }}</span>
                    <span class="drive-label">{{ d.label }}</span>
                    <span class="drive-meta">{{ d.driveType }}</span>
                    <span class="drive-free">
                      可用 {{ humanSize(d.freeBytes) }}
                      <template v-if="d.totalBytes"> / {{ humanSize(d.totalBytes) }}</template>
                    </span>
                    <el-tag v-if="d.default" size="small" type="primary" effect="light">源盘</el-tag>
                    <el-tag v-else-if="d.suggested" size="small" type="success" effect="light">推荐</el-tag>
                    <el-tag
                      v-for="t in d.targets || []"
                      :key="t.leaf"
                      v-show="t.exists"
                      size="small"
                      effect="plain"
                    >已有 {{ t.leaf }}</el-tag>
                    <span v-if="d.note && !d.default" class="drive-note">{{ d.note }}</span>
                  </el-radio>
                </label>
              </div>
              <div v-else class="tip">
                {{ programDrivesLoading ? '正在枚举本机盘符…' : '未检测到可用的本地固定盘（C 盘与 U 盘 / 移动硬盘不可选）' }}
              </div>

              <div class="tip tip-rule">
                为保证程序目录稳定可用，只允许还原到<b>本地固定盘</b>：
                <b>C 盘</b>（系统盘）与 <b>U 盘 / 移动硬盘</b>（可移动）、网络盘、光驱均不可选。
              </div>

              <div class="field" style="margin-top: 12px; margin-bottom: 0;">
                <label style="margin-bottom: 6px;">
                  目标根目录
                  <span class="lbl-hint">各归档会落到它下面的同名子目录</span>
                </label>
                <el-input
                  v-model="programTargetDir"
                  placeholder="留空则用默认落点"
                  clearable
                  :class="{ 'is-invalid': targetDirError }"
                >
                  <template #prepend>解压到</template>
                </el-input>
                <div v-if="targetDirError" class="field-error">{{ targetDirError }}</div>
                <div v-else-if="programResolvedTargetDir" class="tip">
                  当前归档将解压到 <code>{{ programResolvedTargetDir }}</code>
                </div>
              </div>
            </div>

            <el-button
              type="success"
              size="large"
              class="big-btn"
              :loading="programsRestoring"
              :disabled="!programsRestorePath || !programDrives.length || !!targetDirError"
              @click="doProgramsRestore"
            >
              <el-icon class="btn-ico"><IconUpload /></el-icon>开始还原
            </el-button>

            <transition name="fade">
              <div
                v-if="programsRestoreMsg"
                class="result"
                :class="programsRestoreOK ? 'ok' : 'err'"
              >
                {{ programsRestoreMsg }}
                <div v-if="programsRestoreErrors.length" class="err-detail">
                  <div class="path-hd">错误详情：</div>
                  <div
                    v-for="(e, i) in programsRestoreErrors"
                    :key="'er' + i"
                    class="err-line path-bad"
                  >
                    {{ e }}
                  </div>
                </div>
              </div>
            </transition>
          </section>
        </main>
      </el-tab-pane>

      <!-- ============ 系统配置（环境变量 + Hosts）============ -->
      <el-tab-pane name="system">
        <template #label>
          <span class="tab-label">
            <el-icon class="tab-ico"><IconSetting /></el-icon>系统配置
          </span>
        </template>

        <main class="main main-system">
          <!-- 左栏：详情 + 导出 -->
          <div class="col-left">
            <!-- 详情 -->
            <section class="info-card">
              <div class="info-row">
                <span class="info-key">用户变量</span>
                <span class="info-val mono">HKCU\Environment</span>
              </div>
              <div class="info-row">
                <span class="info-key">系统变量</span>
                <span class="info-val mono">HKLM\...\Session Manager\Environment</span>
              </div>
              <div class="info-row">
                <span class="info-key">Hosts</span>
                <span class="info-val mono">C:\Windows\System32\drivers\etc\hosts</span>
              </div>
              <div class="info-row">
                <span class="info-key">备份根</span>
                <span class="info-val mono">{{ backupDir }}\system\</span>
              </div>
              <div class="info-tip">
                HKCU 环境变量无需管理员；<b>HKLM 与 Hosts 需要管理员权限</b>
                （请以右键 → 以管理员身份运行）。每次备份覆盖现有文件，只保留一份最新。
                还原 Hosts 前会自动备份当前 Hosts 为
                <code>hosts.backup_&lt;时间戳&gt;</code>。
              </div>
            </section>

            <!-- 导出 -->
            <section class="pane">
              <div class="pane-hd">
                <span class="ico backup-ico">
                  <el-icon><IconDownload /></el-icon>
                </span>
                <div>
                  <div class="pane-title">导出</div>
                  <div class="pane-desc">把环境变量和 Hosts 导出到 system 目录</div>
                </div>
              </div>

              <el-button
                type="primary"
                size="large"
                class="big-btn"
                :loading="systemBackingUp"
                @click="doSystemBackup()"
              >
                <el-icon class="btn-ico"><IconDownload /></el-icon>开始导出
              </el-button>

              <transition name="fade">
                <div
                  v-if="systemBackupMsg"
                  class="result"
                  :class="systemBackupOK ? 'ok' : 'err'"
                >
                  {{ systemBackupMsg }}
                  <div v-if="systemBackupErrors.length" class="err-detail">
                    <div class="path-hd">错误详情：</div>
                    <div
                      v-for="(e, i) in systemBackupErrors"
                      :key="i"
                      class="err-line path-bad"
                    >
                      {{ e }}
                    </div>
                  </div>
                </div>
              </transition>
            </section>
          </div>

          <!-- 右栏：还原 -->
          <section class="pane">
            <div class="pane-hd">
              <span class="ico restore-ico">
                <el-icon><IconUpload /></el-icon>
              </span>
              <div>
                <div class="pane-title">还原</div>
                <div class="pane-desc">把环境变量和 Hosts 还原到本机</div>
              </div>
            </div>

            <div class="field">
              <label>当前备份</label>
              <div class="fixed-group" v-if="systemBackups.length > 0">
                <code class="grp-name">{{ systemBackups[0].name }}</code>
                <span class="grp-tip">
                  {{ systemBackups[0].modTime }} · {{ systemBackupLabel(systemBackups[0]) }}
                </span>
              </div>
              <div class="tip" v-else-if="!loadingSystemBackups">
                {{ backupDir }}\system\ 下暂无备份，请先导出
              </div>
            </div>

            <div v-if="!isAdmin" class="admin-warn">
              当前非管理员，HKLM 与 Hosts 还原会失败。请右键程序 → 以管理员身份运行
            </div>

            <el-button
              type="success"
              size="large"
              class="big-btn"
              :loading="systemRestoring"
              :disabled="!systemRestoreDir"
              @click="doSystemRestore()"
            >
              <el-icon class="btn-ico"><IconUpload /></el-icon>开始还原
            </el-button>

            <transition name="fade">
              <div
                v-if="systemRestoreMsg"
                class="result"
                :class="systemRestoreOK ? 'ok' : 'err'"
              >
                {{ systemRestoreMsg }}
                <div v-if="systemHostsBackup" class="err-detail">
                  <div class="path-hd">原 Hosts 已自动备份：</div>
                  <div class="err-line mono">{{ systemHostsBackup }}</div>
                </div>
                <div v-if="systemRestoreFixed.length" class="err-detail">
                  <div class="path-hd">已改写的环境变量路径（{{ systemRestoreFixed.length }} 条）：</div>
                  <div v-for="(l, i) in systemRestoreFixed" :key="'rf' + i" class="err-line path-ok">{{ l }}</div>
                </div>
                <div v-if="systemRestoreMissing.length" class="err-detail">
                  <div class="path-hd">仍失效、需人工处理的路径（{{ systemRestoreMissing.length }} 条）：</div>
                  <div v-for="(l, i) in systemRestoreMissing" :key="'rm' + i" class="err-line path-bad">{{ l }}</div>
                </div>
                <div v-if="systemRestoreErrors.length" class="err-detail">
                  <div class="path-hd">错误详情：</div>
                  <div
                    v-for="(e, i) in systemRestoreErrors"
                    :key="'er' + i"
                    class="err-line path-bad"
                  >
                    {{ e }}
                  </div>
                </div>
              </div>
            </transition>
          </section>
        </main>
      </el-tab-pane>
    </el-tabs>

    <!-- 底部 -->
    <footer class="ft">
      <el-button text @click="refreshAll" :loading="loadingBackups || loadingHomeBackups || loadingProgramBackups || loadingSystemBackups">
        <el-icon style="margin-right: 4px;"><IconRefresh /></el-icon>刷新
      </el-button>
      <span class="ft-user">{{ userHint }}</span>
    </footer>

    <!-- 计划任务还原预览弹窗 -->
    <el-dialog
      v-model="previewVisible"
      title="还原预览"
      width="720px"
      align-center
    >
      <div class="pv-hd">
        即将把 <b>{{ restoreGroup }}</b> 的任务还原到本机，账户将改写为
        <code>{{ targetUser }}</code>
      </div>
      <el-table :data="previewItems" size="small" max-height="380" border>
        <el-table-column prop="taskName" label="任务名" min-width="150" show-overflow-tooltip />
        <el-table-column label="账户改写" min-width="230">
          <template #default="{ row }">
            <div v-for="(n, i) in row.notes" :key="i" class="note-line">{{ n }}</div>
          </template>
        </el-table-column>
        <el-table-column label="程序路径" min-width="230">
          <template #default="{ row }">
            <div class="mono" :class="cmdClass(row)">{{ row.command }}</div>
            <div v-if="row.cmdFix" class="cmd-fix">→ {{ row.cmdFix }}</div>
            <div v-if="!row.cmdExists && row.cmdNote" class="cmd-miss">
              {{ row.cmdNote }}
            </div>
          </template>
        </el-table-column>
      </el-table>

      <div v-if="previewPathFixed.length" class="warn">
        以下路径本机不存在，已自动改写到其他盘符：<br />
        <div v-for="(p, i) in previewPathFixed" :key="i" class="path-line">{{ p }}</div>
      </div>

      <div v-if="previewPathLost.length" class="warn warn-bad">
        以下路径本机不存在，且未在其他盘符找到，还原后任务会跑不起来：<br />
        <div v-for="(p, i) in previewPathLost" :key="i" class="path-line">{{ p }}</div>
      </div>

      <div v-if="previewNeedPwd.length" class="warn">
        以下任务使用存储密码，还原后需手动补密码：<b>{{ previewNeedPwd.join('、') }}</b>
      </div>

      <template #footer>
        <el-button @click="previewVisible = false">取消</el-button>
        <el-button type="primary" :loading="restoring" @click="confirmRestore">
          确认还原
        </el-button>
      </template>
    </el-dialog>

    <!-- 主目录还原预览弹窗 -->
    <el-dialog
      v-model="homePreviewVisible"
      title="主目录还原预览"
      width="780px"
      align-center
    >
      <div class="pv-hd">
        即将把备份中的文件还原到 <code>{{ homePreview.homePath }}</code>。
        备份目录结构与源主目录一致（.ssh/、.m2/、.gradle/ 平铺在备份根下），
        所以"相对路径"就是还原后它在主目录下的相对路径。
        备份里有但目标没有 → 新建；目标已有 → 覆盖；目标独有 → 保留不动。
      </div>

      <div class="pv-summary">
        <span class="sum-pill">合计 {{ homePreview.items?.length || 0 }} 个</span>
        <span class="sum-pill sum-ok">新建 {{ homePreview.createN || 0 }}</span>
        <span class="sum-pill sum-warn">覆盖 {{ homePreview.overwriteN || 0 }}</span>
        <span class="sum-pill">总大小 {{ humanSize(homePreview.totalBytes || 0) }}</span>
      </div>

      <el-table :data="homePreview.items" size="small" max-height="380" border>
        <el-table-column label="分组" width="90">
          <template #default="{ row }">
            <span class="grp-tag" :class="grpClass(row.group)">
              {{ row.group }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="relativePath" label="相对路径（= 主目录下位置）" min-width="220" show-overflow-tooltip />
        <el-table-column label="大小" width="90">
          <template #default="{ row }">{{ humanSize(row.size) }}</template>
        </el-table-column>
        <el-table-column label="动作" width="80">
          <template #default="{ row }">
            <span :class="row.targetExists ? 'act-ow' : 'act-new'">{{ row.action }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="targetPath" label="目标位置" min-width="280" show-overflow-tooltip />
      </el-table>

      <div v-if="(homePreview.items?.length || 0) > 0" class="warn">
        .ssh 内的私有密钥会保留原权限位（600）；覆盖操作不会删除目标位置独有的文件。
      </div>

      <template #footer>
        <el-button @click="homePreviewVisible = false">取消</el-button>
        <el-button type="primary" :loading="homeRestoring" @click="confirmHomeRestore">
          确认还原
        </el-button>
      </template>
    </el-dialog>

    <!-- 程序目录还原预览弹窗 -->
    <el-dialog
      v-model="programsPreviewVisible"
      title="程序目录还原预览"
      width="780px"
      align-center
    >
      <div class="pv-hd">
        即将把归档 <code>{{ programsPreview.archivePath }}</code>
        （源目录 <code>{{ programsPreview.leaf }}</code>）解压到
        <code>{{ programsPreview.targetDir }}</code>。
        目标已有的 → 覆盖；目标没有的 → 新建。
      </div>

      <div v-if="previewTargetShifted" class="warn">
        目标盘与源目录所在盘不同：
        <code>{{ programsPreview.baseDir }}</code> → <code>{{ programsPreview.targetDir }}</code>。
        <template v-if="targetDriveLetter === envFallbackDrive">
          若系统配置里的环境变量指向源目录所在盘，
          还原系统配置时会自动改写到 <code>{{ envFallbackDrive }}</code> 盘的同路径（存在才改）。
        </template>
        <template v-else>
          环境变量指向源目录所在盘的路径
          <b>不会</b>被自动改写到 <code>{{ targetDriveLetter }}</code> ——
          路径兜底只支持改写到 <code>{{ envFallbackDrive }}</code> 盘，还原系统配置后需人工调整。
        </template>
      </div>

      <div class="pv-summary">
        <span class="sum-pill">合计 {{ programsPreview.fileCount || 0 }} 个文件</span>
        <span class="sum-pill sum-ok">新建 {{ programsPreview.createN || 0 }}</span>
        <span class="sum-pill sum-warn">覆盖 {{ programsPreview.overwriteN || 0 }}</span>
        <span class="sum-pill">总大小 {{ humanSize(programsPreview.totalSize || 0) }}</span>
      </div>

      <el-table :data="programsPreview.items" size="small" max-height="380" border>
        <el-table-column prop="relativePath" label="相对路径" min-width="320" show-overflow-tooltip />
        <el-table-column label="大小" width="90">
          <template #default="{ row }">{{ humanSize(row.size) }}</template>
        </el-table-column>
        <el-table-column label="动作" width="80">
          <template #default="{ row }">
            <span :class="row.targetExists ? 'act-ow' : 'act-new'">{{ row.action }}</span>
          </template>
        </el-table-column>
      </el-table>

      <div v-if="(programsPreview.items?.length || 0) > 0" class="warn">
        tar 解压会覆盖目标位置已有同名文件；目标独有的文件不会被删除。
      </div>

      <template #footer>
        <el-button @click="programsPreviewVisible = false">取消</el-button>
        <el-button type="primary" :loading="programsRestoring" @click="confirmProgramsRestore">
          确认还原
        </el-button>
      </template>
    </el-dialog>

    <!-- 程序目录：运行中进程检测弹窗 -->
    <el-dialog
      v-model="programsProcessVisible"
      title="检测到 application 下正在运行的程序"
      width="780px"
      align-center
    >
      <div class="pv-hd">
        备份前检测到 <b>{{ programsProcessList.length }}</b> 个
        从程序目录启动的进程正在运行。
        这些程序打开的 <code>*.exe</code> 在备份期间可能被锁，
        杀进程会丢失未保存的工作，请确认后再继续。
      </div>

      <el-table :data="programsProcessList" size="small" max-height="320" border>
        <el-table-column prop="pid" label="PID" width="80" />
        <el-table-column prop="name" label="程序" min-width="120" />
        <el-table-column prop="source" label="所属目录" width="120" />
        <el-table-column prop="memoryMB" label="内存" width="90">
          <template #default="{ row }">{{ row.memoryMB }} MB</template>
        </el-table-column>
        <el-table-column prop="path" label="路径" min-width="380" show-overflow-tooltip />
      </el-table>

      <div class="warn">
        <b>关闭进程</b> = Stop-Process -Force（按路径精确匹配，仅杀当前用户能杀的）。
        杀不掉的多半是权限不足，会留在「剩余进程」里继续展示。
        <br />
        pc-migrate 自身（当前正在运行的那个）已被自动排除，不会被自己杀掉。
      </div>

      <template #footer>
        <el-button @click="programsProcessVisible = false">取消</el-button>
        <el-button @click="skipProcessCheck = true; doProgramsBackup(true)">
          只备份（忽略）
        </el-button>
        <el-button type="primary" :loading="programsKilling"
                   @click="killProcessesAndBackup">
          关闭进程并备份
        </el-button>
      </template>
    </el-dialog>

    <!-- 系统配置还原预览弹窗 -->
    <el-dialog
      v-model="systemPreviewVisible"
      title="系统配置还原预览"
      width="640px"
      align-center
    >
      <div class="pv-hd">
        即将从 <code>{{ systemPreview.archiveDir }}</code> 还原以下内容到本机。
        HKLM 与 Hosts 需要管理员权限；HKCU 不需要。
      </div>

      <el-table :data="systemPreviewRow" size="small" border>
        <el-table-column label="将还原的项" min-width="500">
          <template #default="{ row }">
            <span class="mono">{{ row }}</span>
          </template>
        </el-table-column>
      </el-table>

      <!-- 环境变量路径跨盘符兜底结果 -->
      <div v-if="systemPreview.fixedCount" class="warn" style="margin-top: 14px;">
        环境变量里有 <b>{{ systemPreview.fixedCount }}</b> 条路径本机不存在，
        已自动改写到 <code>{{ envFallbackDrive }}</code> 盘的同路径：
        <div class="path-scroll">
          <div v-for="(l, i) in systemPreview.fixedLines" :key="'fx' + i" class="path-line">{{ l }}</div>
        </div>
      </div>

      <div v-if="systemPreview.missingCount" class="warn warn-bad" style="margin-top: 14px;">
        以下 <b>{{ systemPreview.missingCount }}</b> 条路径本机不存在，
        且 {{ envFallbackDrive }} 盘也没有同路径，还原后这些变量会指向空目录（需人工处理）：
        <div class="path-scroll">
          <div v-for="(l, i) in systemPreview.missingLines" :key="'ms' + i" class="path-line">{{ l }}</div>
        </div>
      </div>

      <div v-if="!systemPreview.fixedCount && !systemPreview.missingCount" class="warn" style="margin-top: 14px;">
        环境变量中带盘符的路径均已在本机存在，无需改写。
      </div>

      <div class="warn" style="margin-top: 10px;">
        Hosts 文件覆盖前会自动备份当前 Hosts 到
        <code>hosts.backup_&lt;时间戳&gt;</code>。
        环境变量路径的改写只作用于导入的临时 .reg，备份原件保持不变。
      </div>

      <template #footer>
        <el-button @click="systemPreviewVisible = false">取消</el-button>
        <el-button type="primary" :loading="systemRestoring" @click="confirmSystemRestore">
          确认还原
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, computed, watch, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Events } from '@wailsio/runtime'
import {
  Clock as IconClock,
  HomeFilled as IconHome,
  Box as IconBox,
  Setting as IconSetting,
  Download as IconDownload,
  Upload as IconUpload,
  Refresh as IconRefresh,
} from '@element-plus/icons-vue'
import {
  GetGroups,
  GetBackupDir,
  Backup,
  Restore,
  ListBackups,
  PreviewRestore,
  IsAdmin,
  GetCurrentHome,
  BackupHome,
  RestoreHome,
  PreviewHomeRestore,
  ListHomeBackups,
  BackupPrograms,
  ListProgramSources,
  ListProgramBackups,
  ListProgramDrives,
  DefaultProgramRestoreDir,
  ValidateProgramTarget,
  PreviewProgramRestore,
  RestorePrograms,
  ListRunningAppProcesses,
  KillAppProcesses,
  BackupSystem,
  ListSystemBackups,
  PreviewSystemRestore,
  RestoreSystem,
} from '../bindings/pc-migrate/app.js'

// 程序目录：源目录清单与路径兜底盘符由后端 core/programbackup.go 决定，
// 前端不再硬编码任何盘符，避免两边不一致。
// envFallbackDrive 必须与 Go 侧 core/pathfix.go 的兜底盘保持一致。
const envFallbackDrive = 'D:'

// 计划任务备份：固定只备份 my_task 任务组（避免误选）
const FIXED_BACKUP_GROUP = 'my_task'

const backupDir = ref('D:\\backup')
const activeTab = ref('tasks')

// 单实例事件（第二个实例启动时由后端转发）取消订阅函数
let offSecondInstance = null

// ============ 计划任务相关状态 ============
const backups = ref([])
const loadingBackups = ref(false)
const restoreGroup = ref('')
const backingUp = ref(false)
const restoring = ref(false)
const backupMsg = ref('')
const backupOK = ref(false)
const restoreMsg = ref('')
const restoreOK = ref(false)
const backupErrors = ref([])
const backupPathLost = ref([])
const restoreErrors = ref([])
const restorePathFixed = ref([])
const restorePathLost = ref([])
const previewVisible = ref(false)
const previewItems = ref([])
const previewNeedPwd = ref([])
const previewPathFixed = ref([])
const previewPathLost = ref([])
const targetUser = ref('')
const userHint = ref('')
const isAdmin = ref(false)
// 备份面板的"所有任务分组"概览（只展示，不参与选择，硬编码仍生效）
const allGroups = ref([])

// ============ 主目录相关状态 ============
const homeInfo = ref({ homePath: '', username: '' })
const homeBackups = ref([])
const loadingHomeBackups = ref(false)
const homeBackingUp = ref(false)
const homeBackupMsg = ref('')
const homeBackupOK = ref(false)
const homeBackupErrors = ref([])
const homeBackupSkipped = ref([])
const homeRestoreDir = ref('')
const homeRestoring = ref(false)
const homeRestoreMsg = ref('')
const homeRestoreOK = ref(false)
const homeRestoreCreated = ref([])
const homeRestoreOverwritten = ref([])
const homeRestoreErrors = ref([])
const homePreviewVisible = ref(false)
const homePreview = ref({
  homePath: '',
  username: '',
  sourceDir: '',
  items: [],
  overwriteN: 0,
  createN: 0,
  totalBytes: 0,
})

// ============ 程序目录（tar）相关状态 ============
// 源目录清单由后端下发（core.ListProgramSources），前端不硬编码盘符。
const programSources = ref([])
const programsBackups = ref([])
const loadingProgramBackups = ref(false)
const programsBackingUp = ref(false)
const programsBackupMsg = ref('')
const programsBackupOK = ref(false)
const programsBackupErrors = ref([])
const programsBackupResults = ref([]) // 每个源目录一条打包结果
const programsRestorePath = ref('')
const programsRestoring = ref(false)
const programsRestoreMsg = ref('')
const programsRestoreOK = ref(false)
const programsRestoreErrors = ref([])
const programsPreviewVisible = ref(false)
const programsPreview = ref({
  archivePath: '',
  targetDir: '',
  items: [],
  overwriteN: 0,
  createN: 0,
  totalSize: 0,
  fileCount: 0,
})

// 备份前进程检测
const programsProcessVisible = ref(false)
const programsProcessList = ref([])
const programsKilling = ref(false)
const programsChecking = ref(false) // 检测阶段单独 loading，避免按钮无反馈
const skipProcessCheck = ref(false)

// 还原目标盘符选择
const programDrives = ref([])
const programDrivesLoading = ref(false)
const programTargetDrive = ref('')
const programTargetDir = ref('')
const programDefaultDir = ref('')
const targetDirError = ref('') // 手输目标目录非法时的提示

// 目标盘符（"D:"）+ 是否与所有源目录所在盘都不同
const targetDriveLetter = computed(() => (programTargetDrive.value || '').toUpperCase())

// 所有源目录所在的盘符集合（大写 "D:" 形式）
const programSourceDrives = computed(() => {
  const set = new Set()
  for (const s of programSources.value) {
    const m = /^\s*([A-Za-z]):/.exec(s.dir || '')
    if (m) set.add(m[1].toUpperCase() + ':')
  }
  return set
})

const previewTargetShifted = computed(
  () => !!targetDriveLetter.value && !programSourceDrives.value.has(targetDriveLetter.value)
)

// 按源目录分组后的归档列表，供「当前备份」下拉按组展示
const programArchiveGroups = computed(() => {
  const groups = []
  const index = new Map()
  for (const b of programsBackups.value || []) {
    const leaf = b.leaf || '?'
    if (!index.has(leaf)) {
      index.set(leaf, { leaf, sourceDir: b.sourceDir, items: [] })
      groups.push(index.get(leaf))
    }
    index.get(leaf).items.push(b)
  }
  return groups
})

// 当前选中的归档（决定还原落点的末段目录名）
const selectedProgramArchive = computed(
  () => programsBackups.value.find((b) => b.path === programsRestorePath.value) || null
)

// 选中归档在目标根目录下的最终落点
const programResolvedTargetDir = computed(() => {
  const base = (programTargetDir.value || '').trim().replace(/[\\/]+$/, '')
  const leaf = selectedProgramArchive.value?.leaf
  if (!base || !leaf) return ''
  return `${base}\\${leaf}`
})

// ============ 系统配置（环境变量 + Hosts）相关状态 ============
const systemBackups = ref([])
const loadingSystemBackups = ref(false)
const systemBackingUp = ref(false)
const systemBackupMsg = ref('')
const systemBackupOK = ref(false)
const systemBackupErrors = ref([])
const systemRestoreDir = ref('')
const systemRestoring = ref(false)
const systemRestoreMsg = ref('')
const systemRestoreOK = ref(false)
const systemRestoreErrors = ref([])
const systemHostsBackup = ref('')
const systemRestoreFixed = ref([])
const systemRestoreMissing = ref([])
const systemPreviewVisible = ref(false)
const systemPreview = ref({
  archiveDir: '',
  items: [],
  pathItems: [],
  fixedCount: 0,
  missingCount: 0,
  fixedLines: [],
  missingLines: [],
})
const systemPreviewRow = computed(() => systemPreview.value.items || [])

// ============ 工具函数 ============
function cmdClass(row) {
  const p = (row.paths || [])[0]
  if (row.cmdExists) return 'cmd-ok'
  if (row.cmdFix) return 'cmd-warn'
  return p && p.missing ? 'cmd-bad' : 'cmd-idle'
}

// 分组配色：dotfiles/ssh/maven/gradle 各自一种颜色，便于在预览表里区分
function grpClass(g) {
  switch (g) {
    case 'dotfiles': return 'grp-dot'
    case 'ssh':      return 'grp-ssh'
    case 'maven':    return 'grp-maven'
    case 'gradle':   return 'grp-gradle'
    default:         return 'grp-dot'
  }
}

function humanSize(n) {
  if (!n || n <= 0) return '0 B'
  const KB = 1024, MB = KB * 1024, GB = MB * 1024
  if (n >= GB) return (n / GB).toFixed(2) + ' GB'
  if (n >= MB) return (n / MB).toFixed(2) + ' MB'
  if (n >= KB) return (n / KB).toFixed(1) + ' KB'
  return n + ' B'
}

// ============ 计划任务方法 ============
async function refreshBackups() {
  loadingBackups.value = true
  try {
    backups.value = (await ListBackups()) || []
    // 唯一一份：自动取最新的（备份前清旧，这里始终 ≤ 1）
    restoreGroup.value = backups.value[0]?.group || ''
  } catch (e) {
    backups.value = []
  } finally {
    loadingBackups.value = false
  }
}

async function refreshGroups() {
  try {
    allGroups.value = (await GetGroups()) || []
  } catch (e) {
    allGroups.value = []
  }
}

async function refreshHomeInfo() {
  try {
    const r = await GetCurrentHome()
    homeInfo.value = { homePath: r.homePath || '', username: r.username || '' }
  } catch (e) {
    homeInfo.value = { homePath: '', username: '' }
  }
}

async function refreshHomeBackups() {
  loadingHomeBackups.value = true
  try {
    homeBackups.value = (await ListHomeBackups()) || []
    homeRestoreDir.value = homeBackups.value[0]?.dir || ''
  } catch (e) {
    homeBackups.value = []
  } finally {
    loadingHomeBackups.value = false
  }
}

async function refreshProgramSources() {
  try {
    programSources.value = (await ListProgramSources()) || []
  } catch (e) {
    programSources.value = []
  }
}

async function refreshProgramBackups() {
  loadingProgramBackups.value = true
  try {
    const list = (await ListProgramBackups()) || []
    programsBackups.value = list
    // 原选中的归档还在就保持选中，否则回到第一个
    if (!list.some((b) => b.path === programsRestorePath.value)) {
      programsRestorePath.value = list[0]?.path || ''
    }
  } catch (e) {
    programsBackups.value = []
    programsRestorePath.value = ''
  } finally {
    loadingProgramBackups.value = false
  }
}

// 刷新可还原的盘符列表（会带上归档大小用于判断剩余空间）。
// 只在用户选中项为空、或原选中盘不存在时才自动改选，避免覆盖用户的手动选择。
async function refreshProgramDrives() {
  programDrivesLoading.value = true
  try {
    const archSize = programsBackups.value[0]?.size || 0
    const list = (await ListProgramDrives(archSize)) || []
    programDrives.value = list
    const letters = list.map((d) => d.letter)
    if (!letters.includes(programTargetDrive.value)) {
      // 优先取默认（源盘在线），否则取推荐，再否则第一个
      const pick =
        list.find((d) => d.default) || list.find((d) => d.suggested) || list[0]
      programTargetDrive.value = pick?.letter || ''
    }
    if (!programDefaultDir.value) {
      programDefaultDir.value = (await DefaultProgramRestoreDir()) || `${programTargetDrive.value}\\`
    }
  } catch (e) {
    programDrives.value = []
  } finally {
    programDrivesLoading.value = false
  }
}

// 选中的盘符变化时同步目标目录 —— 由下方 watch(programTargetDrive) 统一处理。
// 这里只保留刷新盘符列表的职责。

async function refreshSystemBackups() {
  loadingSystemBackups.value = true
  try {
    systemBackups.value = (await ListSystemBackups()) || []
    systemRestoreDir.value = systemBackups.value[0]?.path || ''
  } catch (e) {
    systemBackups.value = []
  } finally {
    loadingSystemBackups.value = false
  }
}

async function refreshAll() {
  await Promise.all([
    refreshGroups(),
    refreshBackups(),
    refreshHomeBackups(),
    refreshProgramSources(),
    refreshProgramBackups(),
    refreshSystemBackups(),
  ])
  // 盘符列表依赖归档大小，放在 backups 之后
  await refreshProgramDrives()
}

// 系统配置下拉项标签：HKCU / HKLM / Hosts 是否在
function systemBackupLabel(b) {
  const tags = []
  if (b.hkcu) tags.push('HKCU')
  if (b.hklm) tags.push('HKLM')
  if (b.hosts) tags.push('Hosts')
  return tags.length ? tags.join('+') : '空'
}

async function doBackup() {
  backingUp.value = true
  backupMsg.value = ''
  backupErrors.value = []
  backupPathLost.value = []
  try {
    const r = await Backup(FIXED_BACKUP_GROUP)
    backupOK.value = !!r.ok
    backupMsg.value = r.message
    backupErrors.value = r.errors || []
    backupPathLost.value = r.pathLost || []
    if (r.ok) {
      ElMessage.success(r.message)
      await refreshBackups()
      await refreshGroups()
    } else {
      ElMessage.error(r.message)
    }
  } catch (e) {
    backupOK.value = false
    backupMsg.value = String(e)
    ElMessage.error('备份异常：' + e)
  } finally {
    backingUp.value = false
  }
}

async function doRestore() {
  if (!restoreGroup.value) return
  try {
    previewItems.value = (await PreviewRestore(restoreGroup.value, '')) || []
    previewNeedPwd.value = previewItems.value
      .filter((i) => i.needPwd)
      .map((i) => i.taskName)
    const fixed = []
    const lost = []
    for (const it of previewItems.value) {
      for (const p of it.paths || []) {
        const line = `${it.taskName} · ${p.origin}`
        if (p.fixed) fixed.push(`${line} → ${p.final}`)
        else if (p.missing) lost.push(line)
      }
    }
    previewPathFixed.value = fixed
    previewPathLost.value = lost
    targetUser.value = previewItems.value[0]?.notes
      ?.find((n) => n.includes('→'))
      ?.split('→')[1]
      ?.trim() || ''
    previewVisible.value = true
  } catch (e) {
    ElMessage.error('预览失败：' + e)
  }
}

async function confirmRestore() {
  previewVisible.value = false
  restoring.value = true
  restoreMsg.value = ''
  restorePathFixed.value = []
  restorePathLost.value = []
  try {
    const r = await Restore(restoreGroup.value, '')
    restoreOK.value = !!r.ok
    restoreErrors.value = r.errors || []
    let msg = r.message
    if (r.needPwd && r.needPwd.length) {
      msg += `。需补密码：${r.needPwd.join('、')}`
    }
    restoreMsg.value = msg
    restorePathFixed.value = r.pathFixed || []
    restorePathLost.value = r.pathLost || []
    if (r.ok) {
      ElMessage.success(r.message)
    } else {
      ElMessage.error(r.message)
    }
  } catch (e) {
    restoreOK.value = false
    restoreMsg.value = String(e)
    ElMessage.error('还原异常：' + e)
  } finally {
    restoring.value = false
  }
}

// ============ 主目录方法 ============
async function doHomeBackup() {
  homeBackingUp.value = true
  homeBackupMsg.value = ''
  homeBackupErrors.value = []
  homeBackupSkipped.value = []
  try {
    const r = await BackupHome()
    homeBackupOK.value = !!r.ok
    homeBackupMsg.value = r.message
    homeBackupErrors.value = r.errors || []
    homeBackupSkipped.value = r.skipped || []
    if (r.ok) {
      ElMessage.success(r.message)
      await refreshHomeBackups()
    } else {
      ElMessage.error(r.message)
    }
  } catch (e) {
    homeBackupOK.value = false
    homeBackupMsg.value = String(e)
    ElMessage.error('备份异常：' + e)
  } finally {
    homeBackingUp.value = false
  }
}

async function doHomeRestore() {
  if (!homeRestoreDir.value) return
  try {
    homePreview.value = (await PreviewHomeRestore(homeRestoreDir.value)) || homePreview.value
    homePreviewVisible.value = true
  } catch (e) {
    ElMessage.error('预览失败：' + e)
  }
}

async function confirmHomeRestore() {
  homePreviewVisible.value = false
  homeRestoring.value = true
  homeRestoreMsg.value = ''
  homeRestoreCreated.value = []
  homeRestoreOverwritten.value = []
  homeRestoreErrors.value = []
  try {
    const r = await RestoreHome(homeRestoreDir.value)
    homeRestoreOK.value = !!r.ok
    homeRestoreCreated.value = r.created || []
    homeRestoreOverwritten.value = r.overwritten || []
    homeRestoreErrors.value = r.errors || []
    homeRestoreMsg.value = r.message
    if (r.ok) {
      ElMessage.success(r.message)
    } else {
      ElMessage.error(r.message)
    }
  } catch (e) {
    homeRestoreOK.value = false
    homeRestoreMsg.value = String(e)
    ElMessage.error('还原异常：' + e)
  } finally {
    homeRestoring.value = false
  }
}

// ============ 程序目录方法 ============
// doProgramsBackup 入口：先做进程检测（除非显式跳过），再真正备份。
// skip: true 时跳过检测，直接调 BackupPrograms（用于"忽略运行中进程"按钮）。
//
// 检测期间会有明确的视觉反馈，避免用户误以为卡住：
//   - 按钮变 loading（spinner + 文字）
//   - 顶部 toast 提示"正在检测运行中的进程…"
async function doProgramsBackup(skip = false) {
  if (!skip) {
    skipProcessCheck.value = false
    programsChecking.value = true   // 打开按钮 spinner
    const srcNames = (programSources.value || []).map((s) => s.dir).join('、')
    const toast = ElMessage({
      message: `正在检测 ${srcNames || '程序目录'} 下运行中的进程…`,
      type: 'info',
      duration: 0,                  // 不自动关
      showClose: false,
      customClass: 'process-check-toast',
    })
    try {
      const check = (await ListRunningAppProcesses()) || { processes: [] }
      const procs = check.processes || []
      if (procs.length > 0) {
        programsProcessList.value = procs
        programsProcessVisible.value = true
        return // 等用户在弹窗里决定（loading 由弹窗 closed 后续流程接管）
      }
    } catch (e) {
      // 检测失败不阻断备份 —— 继续
      console.warn('进程检测失败：', e)
    } finally {
      toast.close()
      programsChecking.value = false
    }
  }
  await runProgramsBackup()
}

// 弹窗里点了"关闭进程并备份"：先杀，再二次检测剩余，仍有就提示用户
async function killProcessesAndBackup() {
  programsKilling.value = true
  try {
    const r = await KillAppProcesses()
    const remaining = r.processes || []
    if (remaining.length > 0) {
      // 有杀不掉的，更新列表让用户再选
      programsProcessList.value = remaining
      ElMessage.warning(
        `已尝试关闭，仍有 ${remaining.length} 个进程（可能权限不足）`)
      return
    }
    programsProcessVisible.value = false
    ElMessage.success('已关闭所有运行中的进程')
    await runProgramsBackup()
  } catch (e) {
    ElMessage.error('杀进程失败：' + e)
  } finally {
    programsKilling.value = false
  }
}

async function runProgramsBackup() {
  programsBackingUp.value = true
  programsBackupMsg.value = ''
  programsBackupErrors.value = []
  programsBackupResults.value = []
  try {
    const r = await BackupPrograms()
    programsBackupOK.value = !!r.ok
    programsBackupMsg.value = r.message
    programsBackupErrors.value = r.errors || []
    programsBackupResults.value = r.results || []
    if (r.ok) {
      ElMessage.success(r.message)
      await refreshProgramBackups()
    } else {
      ElMessage.error(r.message)
    }
  } catch (e) {
    programsBackupOK.value = false
    programsBackupMsg.value = String(e)
    ElMessage.error('打包异常：' + e)
  } finally {
    programsBackingUp.value = false
  }
}

async function doProgramsRestore() {
  if (!programsRestorePath.value) return
  // 目标盘前置校验：C 盘 / 移动盘 / 不存在的盘直接拦下
  const target = (programTargetDir.value || '').trim() || programTargetDrive.value || ''
  try {
    const chk = await ValidateProgramTarget(target)
    if (chk && chk.ok === false) {
      targetDirError.value = chk.reason || '目标目录不可用'
      ElMessage.error('目标目录不可用：' + targetDirError.value)
      return
    }
  } catch (e) {
    // 校验接口异常不阻断，交给后端兜底
  }
  try {
    programsPreview.value =
      (await PreviewProgramRestore(programsRestorePath.value, target)) || programsPreview.value
    if (programsPreview.value.errors && programsPreview.value.errors.length) {
      ElMessage.error(programsPreview.value.errors[0])
      return
    }
    programsPreviewVisible.value = true
  } catch (e) {
    ElMessage.error('预览失败：' + e)
  }
}

async function confirmProgramsRestore() {
  programsPreviewVisible.value = false
  programsRestoring.value = true
  programsRestoreMsg.value = ''
  programsRestoreErrors.value = []
  try {
    const target = (programTargetDir.value || '').trim() || programTargetDrive.value || ''
    const r = await RestorePrograms(programsRestorePath.value, target)
    programsRestoreOK.value = !!r.ok
    programsRestoreMsg.value = r.message
    programsRestoreErrors.value = r.errors || []
    if (r.ok) {
      ElMessage.success(r.message)
      // 解压后目标盘上就有 application 目录了，刷新盘符状态
      await refreshProgramDrives()
    } else {
      ElMessage.error(r.message)
    }
  } catch (e) {
    programsRestoreOK.value = false
    programsRestoreMsg.value = String(e)
    ElMessage.error('还原异常：' + e)
  } finally {
    programsRestoring.value = false
  }
}

// ============ 系统配置方法 ============
async function doSystemBackup() {
  systemBackingUp.value = true
  systemBackupMsg.value = ''
  systemBackupErrors.value = []
  try {
    const r = await BackupSystem()
    systemBackupOK.value = !!r.ok
    systemBackupMsg.value = r.message
    systemBackupErrors.value = r.errors || []
    if (r.ok) {
      ElMessage.success(r.message)
      await refreshSystemBackups()
    } else {
      ElMessage.error(r.message)
    }
  } catch (e) {
    systemBackupOK.value = false
    systemBackupMsg.value = String(e)
    ElMessage.error('导出异常：' + e)
  } finally {
    systemBackingUp.value = false
  }
}

async function doSystemRestore() {
  if (!systemRestoreDir.value) return
  try {
    systemPreview.value =
      (await PreviewSystemRestore(systemRestoreDir.value)) || systemPreview.value
    systemPreviewVisible.value = true
  } catch (e) {
    ElMessage.error('预览失败：' + e)
  }
}

async function confirmSystemRestore() {
  systemPreviewVisible.value = false
  systemRestoring.value = true
  systemRestoreMsg.value = ''
  systemRestoreErrors.value = []
  systemHostsBackup.value = ''
  systemRestoreFixed.value = []
  systemRestoreMissing.value = []
  try {
    const r = await RestoreSystem(systemRestoreDir.value)
    systemRestoreOK.value = !!r.ok
    systemRestoreMsg.value = r.message
    systemRestoreErrors.value = r.errors || []
    systemHostsBackup.value = r.hostsBackedUp || ''
    systemRestoreFixed.value = r.fixedLines || []
    systemRestoreMissing.value = r.missingLines || []
    if (r.ok) {
      ElMessage.success(r.message)
    } else {
      ElMessage.error(r.message)
    }
  } catch (e) {
    systemRestoreOK.value = false
    systemRestoreMsg.value = String(e)
    ElMessage.error('还原异常：' + e)
  } finally {
    systemRestoring.value = false
  }
}

// 盘符切换时同步目标根目录。
// 只有当目标目录还是「某个盘的根」或为空时才跟着变，
// 用户手改成自定义目录后不再覆盖。
watch(programTargetDrive, (letter) => {
  if (!letter) return
  const looksAuto = !programTargetDir.value || /^[A-Za-z]:\\?$/i.test(programTargetDir.value)
  if (looksAuto) programTargetDir.value = `${letter}\\`
})

// 目标目录变化时向后端确认是否合法（C 盘 / 移动盘 / 不存在的盘都会被拒）
watch(programTargetDir, async (dir) => {
  const v = (dir || '').trim()
  if (!v) {
    targetDirError.value = ''
    return
  }
  try {
    const r = await ValidateProgramTarget(v)
    targetDirError.value = r && r.ok === false ? r.reason || '目标目录不可用' : ''
  } catch (e) {
    targetDirError.value = ''
  }
})

onMounted(async () => {
  // 单实例：再次启动程序时，后端会把第二个实例的启动信息转发到这里
  offSecondInstance = Events.On('app:second-instance', () => {
    ElMessage.info('程序已在运行，已切换到当前窗口')
  })
  try {
    backupDir.value = (await GetBackupDir()) || 'D:\\backup'
  } catch (e) {}
  try {
    isAdmin.value = (await IsAdmin()) || false
    userHint.value = isAdmin.value ? '已获取管理员权限' : '当前非管理员（仅可备份）'
  } catch (e) {
    userHint.value = ''
  }
  await refreshHomeInfo()
  await refreshAll()
})

onUnmounted(() => {
  if (offSecondInstance) {
    offSecondInstance()
    offSecondInstance = null
  }
})
</script>

<style>
/* ============================================================
   设计系统：CSS 变量 + 通用排版
   ============================================================ */
:root {
  /* 调色板 —— 与图标渐变（蓝紫 → 青）呼应 */
  --c-primary:        #4f46e5;
  --c-primary-hover:  #4338ca;
  --c-primary-light:  #ecf0ff;
  --c-cyan:           #06b6d4;
  --c-success:        #10b981;
  --c-success-light:  #ecfdf5;
  --c-warning:        #f59e0b;
  --c-warning-light:  #fffbeb;
  --c-danger:         #ef4444;
  --c-danger-light:   #fef2f2;
  --c-purple:         #7d6cb1;
  --c-purple-light:   #f3f0fb;

  /* 中性色 */
  --c-text:           #1f2329;
  --c-text-2:         #4b5563;
  --c-text-3:         #6b7280;
  --c-text-4:         #9ca3af;
  --c-bg:             #f4f6fb;
  --c-bg-elevated:    #ffffff;
  --c-border:         #e5e7eb;
  --c-border-soft:    #f0f2f5;
  --c-divider:        #e4e7ed;

  /* 圆角与阴影 */
  --r-sm: 6px;
  --r-md: 10px;
  --r-lg: 14px;
  --shadow-sm: 0 1px 2px rgba(15, 23, 42, 0.04);
  --shadow-md: 0 4px 12px rgba(15, 23, 42, 0.06);
  --shadow-lg: 0 12px 32px rgba(15, 23, 42, 0.10);

  /* 字体与节奏 */
  --font-mono: 'Cascadia Mono', 'JetBrains Mono', Consolas, Monaco, monospace;
  --font-sans: 'Microsoft YaHei', 'PingFang SC', -apple-system, BlinkMacSystemFont,
               'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
}

* { box-sizing: border-box; }
html, body, #app { height: 100%; margin: 0; }
body {
  font-family: var(--font-sans);
  background:
    radial-gradient(1100px 600px at -8% -10%, rgba(79, 70, 229, 0.08), transparent 60%),
    radial-gradient(900px 500px at 108% 0%, rgba(6, 182, 212, 0.08), transparent 60%),
    var(--c-bg);
  color: var(--c-text);
  font-size: 14px;
  line-height: 1.55;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  user-select: none;
}

.page {
  height: 100%;
  display: flex;
  flex-direction: column;
}

/* ============================================================
   顶部标题区
   ============================================================ */
.hd {
  padding: 6px 6px 6px;
  background: var(--c-bg-elevated);
  border-bottom: 1px solid var(--c-divider);
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 14px;
}
.hd-brand {
  width: 36px; height: 36px;
  border-radius: 9px;
  background: linear-gradient(135deg, var(--c-primary) 0%, var(--c-cyan) 100%);
  display: flex; align-items: center; justify-content: center;
  color: #fff;
  font-weight: 700;
  font-size: 18px;
  box-shadow: 0 4px 12px rgba(79, 70, 229, 0.30);
  flex-shrink: 0;
}
.hd-text { flex: 1; min-width: 0; }
.hd-title {
  font-size: 17px;
  font-weight: 700;
  letter-spacing: .3px;
  display: flex;
  align-items: center;
  gap: 9px;
  color: var(--c-text);
}
.hd-sub {
  margin-top: 2px;
  font-size: 12px;
  color: var(--c-text-3);
}
.hd-sub code {
  background: var(--c-border-soft);
  padding: 2px 7px;
  border-radius: 4px;
  color: var(--c-text-2);
  font-family: var(--font-mono);
  font-size: 11.5px;
}
.hd-badge {
  font-size: 11.5px;
  font-weight: 600;
  padding: 4px 10px;
  border-radius: 999px;
  background: linear-gradient(135deg, rgba(79,70,229,.10), rgba(6,182,212,.10));
  color: var(--c-primary);
  letter-spacing: .4px;
  flex-shrink: 0;
}

/* ============================================================
   Tabs
   ============================================================ */
.main-tabs {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}
.main-tabs .el-tabs__header {
  margin: 0 6px;
  background: var(--c-bg-elevated);
  border-bottom: 1px solid var(--c-divider);
}
.main-tabs .el-tabs__nav-wrap::after {
  background-color: transparent;
}
.main-tabs .el-tabs__item {
  height: 46px;
  line-height: 46px;
  font-size: 14px;
  font-weight: 500;
  color: var(--c-text-3);
  transition: color .15s;
}
.main-tabs .el-tabs__item:hover {
  color: var(--c-primary);
}
.main-tabs .el-tabs__item.is-active {
  color: var(--c-primary);
  font-weight: 600;
}
.main-tabs .el-tabs__active-bar {
  background-color: var(--c-primary);
  height: 3px;
  border-radius: 2px;
}
.main-tabs .el-tabs__content {
  flex: 1;
  min-height: 0;
  display: flex;
}
.main-tabs .el-tab-pane {
  flex: 1;
  display: flex;
  min-height: 0;
}
.tab-label {
  display: inline-flex;
  align-items: center;
  gap: 7px;
}
.tab-ico {
  font-size: 16px;
  color: var(--c-text-3);
  transition: color .15s;
}
.main-tabs .el-tabs__item.is-active .tab-ico {
  color: var(--c-primary);
}

/* ============================================================
   主体网格
   ============================================================ */
.main {
  flex: 1;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  padding: 6px 6px;
  min-height: 0;
  overflow: auto;
  width: 100%;
}
/* 两栏布局共享：左 = 详情 + 备份/导出，右 = 还原 */
.main-home,
.main-system,
.main-programs {
  grid-template-columns: 1.05fr 1fr;
}
.main-home > .col-left,
.main-system > .col-left,
.main-programs > .col-left {
  display: flex;
  flex-direction: column;
  gap: 20px;
  min-width: 0;
}
.main-home > .pane,
.main-system > .pane,
.main-programs > .pane {
  min-width: 0;
}

/* ============================================================
   信息卡片（主目录 tab 左栏）
   ============================================================ */
.info-card {
  background: var(--c-bg-elevated);
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  padding: 20px 22px 18px;
  display: flex;
  flex-direction: column;
  min-width: 0;
  box-shadow: var(--shadow-sm);
}
.info-row {
  display: flex;
  align-items: baseline;
  margin-bottom: 11px;
  font-size: 13px;
  min-width: 0;
}
.info-row:last-of-type { margin-bottom: 0; }
.info-key {
  width: 72px;
  flex-shrink: 0;
  color: var(--c-text-3);
  font-size: 12.5px;
}
.info-val {
  flex: 1;
  min-width: 0;
  color: var(--c-text);
  font-weight: 500;
  word-break: break-all;
  font-family: var(--font-mono);
  font-size: 12.5px;
  line-height: 1.6;
}
.info-tip {
  margin-top: 14px;
  padding-top: 14px;
  border-top: 1px dashed var(--c-divider);
  font-size: 11.5px;
  color: var(--c-text-3);
  line-height: 1.75;
}
.info-list {
  margin: 4px 0 0 0;
  padding-left: 18px;
}
.info-list li { margin-bottom: 3px; }
.info-list b {
  color: var(--c-primary);
  font-weight: 600;
}

/* ============================================================
   通用面板（备份/还原卡片）
   ============================================================ */
.pane {
  background: var(--c-bg-elevated);
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  padding: 22px 22px 22px;
  display: flex;
  flex-direction: column;
  min-height: 0;
  box-shadow: var(--shadow-sm);
  transition: box-shadow .2s, border-color .2s, transform .2s;
}
.pane:hover {
  box-shadow: var(--shadow-md);
  border-color: #d8dce5;
}

.pane-hd {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 20px;
}
.ico {
  width: 42px; height: 42px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 21px;
  font-weight: 700;
  flex-shrink: 0;
  transition: transform .2s;
}
.pane:hover .ico { transform: scale(1.05); }
.backup-ico {
  background: linear-gradient(135deg, #e0e9ff 0%, #d8f3f9 100%);
  color: var(--c-primary);
}
.restore-ico {
  background: linear-gradient(135deg, #d8f5e6 0%, #d1f0e6 100%);
  color: var(--c-success);
}

.pane-title {
  font-size: 15.5px;
  font-weight: 700;
  color: var(--c-text);
  letter-spacing: .2px;
}
.pane-desc {
  font-size: 12px;
  color: var(--c-text-3);
  margin-top: 3px;
}

/* ============================================================
   表单
   ============================================================ */
.field { margin-bottom: 18px; }
.field label {
  display: block;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--c-text-2);
  margin-bottom: 8px;
  letter-spacing: .2px;
}
.tip {
  font-size: 12px;
  color: var(--c-text-4);
  margin-top: 6px;
}

/* ============================================================
   还原目标盘符选择
   ============================================================ */
.lbl-hint {
  font-weight: 400;
  color: var(--c-text-4);
  font-size: 11.5px;
  margin-left: 6px;
}
.drive-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.drive-item {
  display: block;
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  padding: 9px 12px;
  cursor: pointer;
  transition: border-color .15s, background .15s, box-shadow .15s;
  background: var(--c-bg-elevated);
}
.drive-item:hover {
  border-color: #c7d2fe;
  background: #fafbff;
}
.drive-item.is-checked {
  border-color: var(--c-primary);
  background: var(--c-primary-light);
  box-shadow: 0 0 0 1px rgba(79, 70, 229, .18);
}
.drive-item.is-bad {
  border-color: #fecaca;
  background: var(--c-danger-light);
}
.drive-item .el-radio {
  display: flex;
  width: 100%;
  height: auto;
  align-items: center;
  margin-right: 0;
}
.drive-item .el-radio__label {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12.5px;
  color: var(--c-text-2);
  padding-left: 8px;
  line-height: 1.5;
}
.drive-letter {
  font-family: var(--font-mono);
  font-weight: 700;
  font-size: 13px;
  color: var(--c-text);
  min-width: 22px;
}
.drive-label { color: var(--c-text-2); }
.drive-meta {
  font-size: 11px;
  color: var(--c-text-4);
  background: var(--c-border-soft);
  padding: 1px 6px;
  border-radius: 999px;
}
.drive-free {
  font-family: var(--font-mono);
  font-size: 11.5px;
  color: var(--c-text-3);
}
.drive-note {
  font-size: 11px;
  color: var(--c-text-4);
}
.drive-item.is-bad .drive-note { color: var(--c-danger); }

/* 规则说明 + 输入校验错误 */
.tip-rule {
  margin-top: 8px;
  line-height: 1.7;
}
.tip-rule b {
  color: var(--c-text-2);
  font-weight: 600;
}
.field-error {
  margin-top: 6px;
  font-size: 11.5px;
  color: var(--c-danger);
  line-height: 1.6;
}
.field .el-input.is-invalid .el-input__wrapper {
  box-shadow: 0 0 0 1px var(--c-danger) inset !important;
}

/* 预览弹窗里的长路径列表 */
.path-scroll {
  margin-top: 6px;
  max-height: 150px;
  overflow: auto;
}

/* 固定组名提示 */
.fixed-group {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  background: var(--c-border-soft);
  border: 1px dashed var(--c-divider);
  border-radius: var(--r-md);
}
.fixed-group .grp-name {
  font-family: var(--font-mono);
  font-size: 13px;
  font-weight: 600;
  color: var(--c-primary);
  background: rgba(79, 70, 229, 0.10);
  padding: 2px 9px;
  border-radius: 5px;
}
.fixed-group .grp-tip {
  font-size: 12px;
  color: var(--c-text-3);
}

/* 程序目录：多归档分组选择（每个源目录一组，组内单选） */
.archive-picker {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: 240px;
  overflow: auto;
}
.archive-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px 14px;
  background: var(--c-border-soft);
  border: 1px dashed var(--c-divider);
  border-radius: var(--r-md);
}
.archive-group .grp-name {
  align-self: flex-start;
  font-family: var(--font-mono);
  font-size: 13px;
  font-weight: 600;
  color: var(--c-primary);
  background: rgba(79, 70, 229, 0.10);
  padding: 2px 9px;
  border-radius: 5px;
}
.archive-group .grp-tip {
  font-size: 12px;
  color: var(--c-text-3);
  margin-left: 8px;
}

/* 任务分组概览：列出机器上所有组，仅 my_task 会被备份 */
.group-overview {
  margin-top: 10px;
  padding: 10px 12px;
  background: var(--c-bg);
  border-radius: var(--r-sm);
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  font-size: 11.5px;
  color: var(--c-text-3);
}
.group-overview .grp-ov-hd {
  font-weight: 600;
  color: var(--c-text-2);
  margin-right: 4px;
}
.group-overview .grp-ov-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--c-bg-elevated);
  border: 1px solid var(--c-border);
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--c-text-3);
}
.group-overview .grp-ov-tag em {
  font-style: normal;
  color: var(--c-text-4);
}
.group-overview .grp-ov-tag.is-current {
  background: rgba(79, 70, 229, 0.10);
  border-color: rgba(79, 70, 229, 0.30);
  color: var(--c-primary);
  font-weight: 600;
}
.group-overview .grp-ov-tag.is-current em {
  color: var(--c-primary);
}
.group-overview .grp-ov-tag .grp-ov-skip {
  font-style: normal;
  font-size: 10px;
  padding: 0 5px;
  background: var(--c-border-soft);
  border-radius: 8px;
  color: var(--c-text-4);
  margin-left: 2px;
}
.group-overview .grp-ov-tag.is-current .grp-ov-skip {
  display: none;
}
.group-overview .grp-ov-warn {
  width: 100%;
  margin-top: 4px;
  font-size: 11.5px;
  color: var(--c-danger);
  font-weight: 500;
}

/* ============================================================
   主按钮（带渐变）
   ============================================================ */
.big-btn {
  width: 100%;
  height: 48px;
  font-size: 14.5px;
  font-weight: 600;
  letter-spacing: .5px;
  margin-top: auto;
  border-radius: var(--r-md);
  border: none !important;
  transition: transform .15s, box-shadow .15s, filter .15s;
}
.big-btn:not(.is-disabled):hover {
  transform: translateY(-1px);
  filter: brightness(1.05);
}
.big-btn:not(.is-disabled):active {
  transform: translateY(0);
}
.big-btn.el-button--primary {
  background: linear-gradient(135deg, var(--c-primary) 0%, var(--c-cyan) 100%) !important;
  color: #fff !important;
  box-shadow: 0 4px 14px rgba(79, 70, 229, 0.28);
}
.big-btn.el-button--success {
  background: linear-gradient(135deg, var(--c-success) 0%, #14b8a6 100%) !important;
  color: #fff !important;
  box-shadow: 0 4px 14px rgba(16, 185, 129, 0.28);
}
.btn-ico { font-size: 16px; margin-right: 5px; }

/* ============================================================
   结果展示
   ============================================================ */
.result {
  margin-top: 14px;
  padding: 12px 14px;
  border-radius: var(--r-md);
  font-size: 12.5px;
  line-height: 1.65;
  word-break: break-all;
  border-left: 3px solid transparent;
}
.result.ok {
  background: var(--c-success-light);
  color: #047857;
  border: 1px solid #d1fae5;
  border-left-color: var(--c-success);
}
.result.err {
  background: var(--c-danger-light);
  color: #b91c1c;
  border: 1px solid #fecaca;
  border-left-color: var(--c-danger);
}

/* ============================================================
   底部
   ============================================================ */
.ft {
  padding: 6px 6px;
  background: var(--c-bg-elevated);
  border-top: 1px solid var(--c-divider);
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  color: var(--c-text-3);
  flex-shrink: 0;
}
.ft-user { font-family: var(--font-mono); font-weight: 500; }

/* ============================================================
   弹窗
   ============================================================ */
.pv-hd {
  font-size: 13px;
  color: var(--c-text-2);
  margin-bottom: 14px;
  line-height: 1.75;
  padding: 12px 14px;
  background: var(--c-border-soft);
  border-radius: var(--r-md);
  border-left: 3px solid var(--c-primary);
}
.pv-hd code {
  background: rgba(79, 70, 229, 0.08);
  padding: 1px 7px;
  border-radius: 4px;
  font-family: var(--font-mono);
  color: var(--c-primary);
  font-size: 12px;
  font-weight: 600;
}
.pv-summary {
  margin-bottom: 12px;
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.sum-pill {
  font-size: 12px;
  padding: 4px 12px;
  border-radius: 999px;
  background: var(--c-border-soft);
  color: var(--c-text-2);
  border: 1px solid var(--c-border);
  font-weight: 500;
}
.sum-pill.sum-ok {
  background: var(--c-success-light);
  color: #047857;
  border-color: #a7f3d0;
}
.sum-pill.sum-warn {
  background: var(--c-warning-light);
  color: #b45309;
  border-color: #fde68a;
}

/* 分组标签 */
.grp-tag {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 999px;
  font-family: var(--font-mono);
  font-weight: 600;
}
.grp-dot    { background: var(--c-primary-light); color: var(--c-primary); border: 1px solid #c7d2fe; }
.grp-ssh    { background: var(--c-warning-light); color: #b45309; border: 1px solid #fde68a; }
.grp-maven  { background: var(--c-success-light); color: #047857; border: 1px solid #a7f3d0; }
.grp-gradle { background: var(--c-purple-light);  color: var(--c-purple); border: 1px solid #ddd6fe; }
.act-new { color: #047857; font-weight: 700; }
.act-ow  { color: #b45309; font-weight: 700; }

/* ============================================================
   文本 / 路径
   ============================================================ */
.note-line { font-size: 12px; color: var(--c-text-2); line-height: 1.75; }
.mono { font-family: var(--font-mono); font-size: 12px; color: var(--c-text-3); }
.err-detail {
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px dashed rgba(0, 0, 0, 0.08);
  max-height: 160px;
  overflow: auto;
}
.err-line {
  font-family: var(--font-mono);
  font-size: 11.5px;
  line-height: 1.7;
  word-break: break-all;
  color: var(--c-text-2);
}

.admin-warn {
  margin-top: 14px;
  padding: 11px 14px;
  background: var(--c-danger-light);
  border: 1px solid #fecaca;
  border-left: 3px solid var(--c-danger);
  border-radius: var(--r-md);
  font-size: 12.5px;
  color: #b91c1c;
  line-height: 1.6;
}

.warn {
  margin-top: 14px;
  padding: 11px 14px;
  background: var(--c-warning-light);
  border: 1px solid #fde68a;
  border-left: 3px solid var(--c-warning);
  border-radius: var(--r-md);
  font-size: 12.5px;
  color: #b45309;
  line-height: 1.6;
}
.warn-bad {
  background: var(--c-danger-light);
  border-color: #fecaca;
  border-left-color: var(--c-danger);
  color: #b91c1c;
}
.path-line {
  font-family: var(--font-mono);
  font-size: 11.5px;
  line-height: 1.75;
  word-break: break-all;
  color: var(--c-text-2);
}
.path-hd {
  font-size: 11.5px;
  font-weight: 700;
  margin-bottom: 5px;
  opacity: .85;
  text-transform: uppercase;
  letter-spacing: .3px;
}
.path-ok { color: #b45309; }
.path-bad { color: #b91c1c; }

/* ============================================================
   命令路径状态
   ============================================================ */
.cmd-ok { color: var(--c-text-2); }
.cmd-idle { color: var(--c-text-4); }
.cmd-warn { color: #b45309; }
.cmd-bad { color: #b91c1c; }
.cmd-fix {
  font-family: var(--font-mono);
  font-size: 11.5px;
  color: #b45309;
  line-height: 1.7;
  word-break: break-all;
}
.cmd-miss {
  font-size: 11px;
  color: #b91c1c;
  line-height: 1.6;
}

/* ============================================================
   过渡
   ============================================================ */
.fade-enter-active, .fade-leave-active { transition: opacity .25s, transform .25s; }
.fade-enter-from, .fade-leave-to { opacity: 0; transform: translateY(4px); }

/* ============================================================
   Element Plus 微调
   ============================================================ */
.main-tabs .el-select .el-input__wrapper {
  box-shadow: 0 0 0 1px var(--c-border) inset !important;
  transition: box-shadow .15s;
}
.main-tabs .el-select .el-input__wrapper:hover {
  box-shadow: 0 0 0 1px #c7d2fe inset !important;
}
.main-tabs .el-select .el-input.is-focus .el-input__wrapper {
  box-shadow: 0 0 0 1px var(--c-primary) inset !important;
}
</style>