<template>
  <div class="page">
    <!-- Tab 切换 -->
    <el-tabs v-model="activeTab" class="main-tabs" stretch>
      <el-tab-pane name="config">
        <template #label>
          <span class="tab-label">
            <el-icon class="tab-ico"><IconSetting /></el-icon>计划任务与配置
          </span>
        </template>

        <main class="main main-config">
          <section class="pane">
            <div class="pane-hd">
              <span class="ico backup-ico">
                <el-icon><IconDownload /></el-icon>
              </span>
              <div>
                <div class="pane-title">备份</div>
                <div class="pane-desc">同时备份计划任务、主目录和系统配置，覆盖对应的旧备份</div>
              </div>
            </div>

            <div class="field">
              <label>计划任务</label>
              <div class="fixed-group">
                <code class="grp-name">{{ FIXED_BACKUP_GROUP }}</code>
                <span class="grp-tip" v-if="taskGroup">仅备份该组的 {{ taskGroup.taskCount }} 个任务</span>
                <span class="grp-tip" v-else>未检测到该组的任务，旧备份将保留</span>
                <el-popover v-if="allGroups.length" placement="bottom" :width="320" trigger="click">
                  <template #reference>
                    <el-button link type="primary" size="small">查看分组</el-button>
                  </template>
                  <div class="group-overview">
                    <span
                      v-for="g in allGroups"
                      :key="g.name"
                      class="grp-ov-tag"
                      :class="{ 'is-current': g.name === FIXED_BACKUP_GROUP }"
                    >
                      {{ g.name }} <em>({{ g.taskCount }})</em>
                      <i v-if="g.name !== FIXED_BACKUP_GROUP" class="grp-ov-skip">已忽略</i>
                    </span>
                  </div>
                </el-popover>
              </div>
            </div>

            <div class="field">
              <label>主目录配置</label>
              <div class="info-row">
                <span class="info-key">当前用户</span>
                <span class="info-val">{{ homeInfo.username || '—' }}</span>
              </div>
              <div class="info-row">
                <span class="info-key">主目录</span>
                <span class="info-val">{{ homeInfo.homePath || '—' }}</span>
              </div>
              <div class="info-row">
                <span class="info-key">备份目录</span>
                <span class="info-val">{{ backupDir }}\home_{{ homeInfo.username }}</span>
              </div>
              <ul class="info-list">
                <li>顶层点文件（如 .gitconfig、.bashrc）和整个 .ssh 目录</li>
                <li>Maven 的 settings.xml、toolchains.xml</li>
                <li>Gradle 的 gradle.properties、init.gradle*、init.d/*.gradle*</li>
              </ul>
              <div class="tip">不包含 .vscode、.git、.npm 等其他点开头目录。</div>
            </div>

            <div class="field">
              <label>系统配置</label>
              <div class="info-row">
                <span class="info-key">用户变量</span>
                <span class="info-val">HKCU\Environment</span>
              </div>
              <div class="info-row">
                <span class="info-key">系统变量</span>
                <span class="info-val">HKLM\...\Session Manager\Environment</span>
              </div>
              <div class="info-row">
                <span class="info-key">Hosts</span>
                <span class="info-val">C:\Windows\System32\drivers\etc\hosts</span>
              </div>
              <div class="info-row">
                <span class="info-key">备份目录</span>
                <span class="info-val">{{ backupDir }}\system</span>
              </div>
              <div class="tip">完整备份系统变量和 Hosts 需要管理员权限。</div>
            </div>

            <el-button
              type="primary"
              size="large"
              class="big-btn"
              :loading="configAction === 'backup'"
              :disabled="configBusy"
              @click="backupConfig"
            >
              <el-icon class="btn-ico"><IconDownload /></el-icon>一键备份
            </el-button>
            <ConfigResults :results="configBackupResults" />
          </section>

          <section class="pane">
            <div class="pane-hd">
              <span class="ico restore-ico">
                <el-icon><IconUpload /></el-icon>
              </span>
              <div>
                <div class="pane-title">还原</div>
                <div class="pane-desc">确认预览后统一还原，自动跳过没有备份的项目</div>
              </div>
            </div>

            <div class="field">
              <label>计划任务</label>
              <div class="fixed-group" v-if="taskBackup">
                <code class="grp-name">{{ taskBackup.group }}</code>
                <span class="grp-tip">{{ taskBackup.modTime }} · {{ taskBackup.xmlCount }} 个任务</span>
              </div>
              <div class="tip" v-else-if="!loadingBackups">暂无计划任务备份</div>
            </div>

            <div class="field">
              <label>主目录配置</label>
              <div class="fixed-group" v-if="homeBackup">
                <code class="grp-name">home_{{ homeBackup.username }}</code>
                <span class="grp-tip">
                  {{ homeBackup.modTime }} ·
                  dotfiles {{ homeBackup.dotfileCount }} · ssh {{ homeBackup.sshFileCount }} ·
                  maven {{ homeBackup.mavenFileCount }} · gradle {{ homeBackup.gradleFileCount }}
                </span>
              </div>
              <div class="tip" v-else-if="!loadingHomeBackups">暂无主目录备份</div>
            </div>

            <div class="field">
              <label>系统配置</label>
              <div class="fixed-group" v-if="systemBackup">
                <code class="grp-name">{{ systemBackup.name }}</code>
                <span class="grp-tip">{{ systemBackup.modTime }} · {{ systemBackupLabel(systemBackup) }}</span>
              </div>
              <div class="tip" v-else-if="!loadingSystemBackups">暂无系统配置备份</div>
              <div v-if="!isAdmin && (taskBackup || systemBackup?.hklm || systemBackup?.hosts)" class="admin-warn">
                还原计划任务、系统变量和 Hosts 需要管理员权限。
              </div>
            </div>

            <el-button
              type="success"
              size="large"
              class="big-btn"
              :loading="configAction === 'preview' || configAction === 'restore'"
              :disabled="configBusy || (!taskBackup && !homeBackup && !systemBackup)"
              @click="previewConfigRestore"
            >
              <el-icon class="btn-ico"><IconUpload /></el-icon>一键还原
            </el-button>
            <ConfigResults :results="configRestoreResults" />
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

    </el-tabs>

    <!-- 底部 -->
    <footer class="ft">
      <el-button text :disabled="!!configAction" @click="refreshAll" :loading="loadingBackups || loadingHomeBackups || loadingProgramBackups || loadingSystemBackups">
        <el-icon style="margin-right: 4px;"><IconRefresh /></el-icon>刷新
      </el-button>
      <span class="ft-path" :title="backupDir">固定备份目录 <code>{{ backupDir }}</code></span>
      <span class="ft-user">{{ userHint }}</span>
    </footer>

    <!-- 配置还原共用一次预览和确认 -->
    <el-dialog
      v-model="configPreviewVisible"
      title="还原预览"
      width="min(860px, 94vw)"
      align-center
    >
      <div class="config-preview">
        <div class="pv-summary">
          <span class="sum-pill" :class="{ 'sum-ok': taskPreview }">计划任务 · {{ taskPreview ? taskPreview.items.length + ' 个' : '跳过' }}</span>
          <span class="sum-pill" :class="{ 'sum-ok': homePreview }">主目录配置 · {{ homePreview ? homePreview.items.length + ' 个文件' : '跳过' }}</span>
          <span class="sum-pill" :class="{ 'sum-ok': systemPreview }">系统配置 · {{ systemPreview ? systemPreview.items.length + ' 项' : '跳过' }}</span>
        </div>
        <section v-if="taskPreview">
          <h3>计划任务</h3>
          <div class="pv-hd">
            将 <code>{{ taskPreview.group }}</code> 分组的任务注册到本机，覆盖同名任务。
            <b v-if="!isAdmin">当前没有管理员权限，计划任务还原会失败。</b>
          </div>
          <el-table :data="taskPreview.items" size="small" max-height="200" border>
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

          <div v-if="taskPreview.fixed.length" class="warn">
            以下路径本机不存在，将自动改写到其他盘符：<br />
            <div v-for="(p, i) in taskPreview.fixed" :key="i" class="path-line">{{ p }}</div>
          </div>

          <div v-if="taskPreview.lost.length" class="warn warn-bad">
            以下路径本机不存在，且未在其他盘符找到，还原后任务可能无法运行：<br />
            <div v-for="(p, i) in taskPreview.lost" :key="i" class="path-line">{{ p }}</div>
          </div>

          <div v-if="taskPreview.needPwd.length" class="warn">
            以下任务使用存储密码，还原后需手动补密码：<b>{{ taskPreview.needPwd.join('、') }}</b>
          </div>
        </section>

        <section v-if="homePreview">
          <h3>主目录配置</h3>
          <div class="pv-hd">
            从 <code>{{ homePreview.sourceDir }}</code> 还原到 <code>{{ homePreview.homePath }}</code>。
            同名文件会被覆盖，目标目录独有的文件会保留。
          </div>
          <div class="pv-summary">
            <span class="sum-pill">合计 {{ homePreview.items?.length || 0 }} 个</span>
            <span class="sum-pill sum-ok">新建 {{ homePreview.createN || 0 }}</span>
            <span class="sum-pill sum-warn">覆盖 {{ homePreview.overwriteN || 0 }}</span>
            <span class="sum-pill">总大小 {{ humanSize(homePreview.totalBytes || 0) }}</span>
          </div>

          <el-table :data="homePreview.items" size="small" max-height="220" border>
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
        </section>

        <section v-if="systemPreview">
          <h3>系统配置</h3>
          <div class="pv-hd">
            从 <code>{{ systemPreview.archiveDir }}</code> 还原以下内容到本机。
            还原系统变量和 Hosts 需要管理员权限。
          </div>
          <el-table :data="systemPreview.items" size="small" border>
            <el-table-column label="将还原的项" min-width="500">
              <template #default="{ row }">
                <span class="mono">{{ row }}</span>
              </template>
            </el-table-column>
          </el-table>

          <!-- 环境变量路径跨盘符兜底结果 -->
          <div v-if="systemPreview.fixedCount" class="warn" style="margin-top: 14px;">
            环境变量里有 <b>{{ systemPreview.fixedCount }}</b> 条路径本机不存在，
            将自动改写到 <code>{{ envFallbackDrive }}</code> 盘的同路径：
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
        </section>
      </div>

      <template #footer>
        <el-button @click="configPreviewVisible = false">取消</el-button>
        <el-button type="primary" :loading="configAction === 'restore'" @click="confirmConfigRestore">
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
  </div>
</template>

<script setup>
import { ref, onMounted, computed, watch, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import ConfigResults from './ConfigResults.vue'
import { Events } from '@wailsio/runtime'
import {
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

const backupDir = ref('C:\\backup')
const activeTab = ref('config')

// 单实例事件（第二个实例启动时由后端转发）取消订阅函数
let offSecondInstance = null

// ============ 计划任务相关状态 ============
const taskBackup = ref(null)
const taskPreview = ref(null)
const loadingBackups = ref(false)
const userHint = ref('')
const isAdmin = ref(false)
// 备份面板的"所有任务分组"概览（只展示，不参与选择，硬编码仍生效）
const allGroups = ref([])
const taskGroup = computed(() => allGroups.value.find(g => g.name === FIXED_BACKUP_GROUP))

// ============ 计划任务与配置 ============
const homeInfo = ref({ homePath: '', username: '' })
const homeBackup = ref(null)
const systemBackup = ref(null)
const loadingHomeBackups = ref(false)
const loadingSystemBackups = ref(false)
const configAction = ref('')
const configBusy = computed(() =>
  !!configAction.value || loadingBackups.value || loadingHomeBackups.value || loadingSystemBackups.value
)
const configBackupResults = ref([])
const configRestoreResults = ref([])
const configPreviewVisible = ref(false)
const homePreview = ref(null)
const systemPreview = ref(null)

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
    // 备份根目录可能还有其他含 XML 的目录，只还原固定任务组。
    taskBackup.value = (await ListBackups())?.find(b => b.group === FIXED_BACKUP_GROUP) || null
  } catch (e) {
    taskBackup.value = null
    ElMessage.error('读取计划任务备份失败：' + e)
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
    homeBackup.value = (await ListHomeBackups())?.[0] || null
  } catch (e) {
    homeBackup.value = null
    ElMessage.error('读取主目录备份失败：' + e)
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
    systemBackup.value = (await ListSystemBackups())?.[0] || null
  } catch (e) {
    systemBackup.value = null
    ElMessage.error('读取系统配置备份失败：' + e)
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

// 当前系统备份包含的项目
function systemBackupLabel(b) {
  const tags = []
  if (b.hkcu) tags.push('HKCU')
  if (b.hklm) tags.push('HKLM')
  if (b.hosts) tags.push('Hosts')
  return tags.length ? tags.join('+') : '空'
}

async function previewTasks(backup) {
  const items = await PreviewRestore(backup.group, backup.dir)
  if (!items?.length) return null

  const fixed = []
  const lost = []
  const needPwd = []
  for (const item of items) {
    if (item.needPwd) needPwd.push(item.taskName)
    for (const path of item.paths || []) {
      const line = `${item.taskName} · ${path.origin}`
      if (path.fixed) fixed.push(`${line} → ${path.final}`)
      else if (path.missing) lost.push(line)
    }
  }
  return { group: backup.group, dir: backup.dir, items, fixed, lost, needPwd }
}

// 各类备份独立写入，一项失败也要保留其他项的结果。
async function runConfigAction(label, action) {
  try {
    const result = await action()
    const warning = [result.errors, result.skipped, result.missingLines, result.pathLost, result.needPwd]
      .some(list => list?.length)
    return { label, ...result, warning }
  } catch (e) {
    return { label, ok: false, message: String(e) }
  }
}

function showConfigSummary(action, results) {
  const message = results.map(r => {
    const status = !r.ok ? '失败' : r.warning ? '需检查' : '完成'
    return r.label + action + status
  }).join('，')
  if (results.every(r => !r.ok)) ElMessage.error(message)
  else if (results.some(r => !r.ok || r.warning)) ElMessage.warning(message)
  else ElMessage.success(message)
}

async function backupSystemConfig() {
  const result = await BackupSystem()
  // 系统备份只要成功一项就会返回 ok，单独列出本次没备份的项。
  if (result.ok) {
    result.skipped = []
    if (!result.hkcu) result.skipped.push('用户环境变量')
    if (!result.hklm) result.skipped.push('系统环境变量')
    if (!result.hosts) result.skipped.push('Hosts')
  }
  return result
}

async function backupConfig() {
  if (configBusy.value) return
  configAction.value = 'backup'
  configBackupResults.value = []
  configRestoreResults.value = []
  try {
    configBackupResults.value = await Promise.all([
      runConfigAction('计划任务', () => Backup(FIXED_BACKUP_GROUP)),
      runConfigAction('主目录配置', BackupHome),
      runConfigAction('系统配置', backupSystemConfig),
    ])
    showConfigSummary('备份', configBackupResults.value)
    await Promise.all([refreshBackups(), refreshGroups(), refreshHomeBackups(), refreshSystemBackups()])
  } finally {
    configAction.value = ''
  }
}

async function previewConfigRestore() {
  if (configBusy.value) return
  configAction.value = 'preview'
  try {
    const [tasks, home, system] = await Promise.all([
      taskBackup.value ? previewTasks(taskBackup.value) : null,
      homeBackup.value ? PreviewHomeRestore(homeBackup.value.dir) : null,
      systemBackup.value ? PreviewSystemRestore(systemBackup.value.path) : null,
    ])
    taskPreview.value = tasks
    homePreview.value = home?.items?.length ? home : null
    systemPreview.value = system?.items?.length ? system : null
    if (!taskPreview.value && !homePreview.value && !systemPreview.value) {
      ElMessage.warning('没有可还原的项目，请刷新备份列表')
      return
    }
    configPreviewVisible.value = true
  } catch (e) {
    ElMessage.error('配置还原预览失败：' + e)
  } finally {
    configAction.value = ''
  }
}

async function confirmConfigRestore() {
  if (!configPreviewVisible.value || configBusy.value) return
  configPreviewVisible.value = false
  configAction.value = 'restore'
  configRestoreResults.value = []
  try {
    // 只还原用户刚刚预览过的备份。
    const actions = []
    if (taskPreview.value) {
      const { group, dir } = taskPreview.value
      actions.push(runConfigAction('计划任务', () => Restore(group, dir)))
    }
    if (homePreview.value) {
      actions.push(runConfigAction('主目录配置', () => RestoreHome(homePreview.value.sourceDir)))
    }
    if (systemPreview.value) {
      actions.push(runConfigAction('系统配置', () => RestoreSystem(systemPreview.value.archiveDir)))
    }
    configRestoreResults.value = await Promise.all(actions)
    showConfigSummary('还原', configRestoreResults.value)
  } finally {
    configAction.value = ''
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
    backupDir.value = (await GetBackupDir()) || 'C:\\backup'
  } catch (e) {}
  try {
    isAdmin.value = (await IsAdmin()) || false
    userHint.value = isAdmin.value ? '已获取管理员权限' : '当前非管理员'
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
.main-config {
  grid-template-columns: repeat(2, minmax(0, 1fr));
  grid-template-rows: minmax(max-content, 1fr);
}
.main-config .pane-hd { margin-bottom: 14px; }
.main-config .field { margin-bottom: 14px; }
.main-config .grp-tip { flex: 1; }
.main-config .info-row { margin-bottom: 5px; }
.main-config .info-list { font-size: 12px; color: var(--c-text-2); }
.main-config .fixed-group { overflow-wrap: anywhere; }
.config-preview {
  max-height: 70vh;
  overflow: auto;
  overflow-wrap: anywhere;
}
.config-preview h3 {
  margin: 12px 0 8px;
  font-size: 15px;
  color: var(--c-text);
}

.main-programs {
  grid-template-columns: 1.05fr 1fr;
}
.main-programs > .col-left {
  display: flex;
  flex-direction: column;
  gap: 20px;
  min-width: 0;
}
.main-programs > .pane {
  min-width: 0;
}

/* ============================================================
   信息卡片（程序目录左栏）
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
  max-height: 240px;
  overflow: auto;
  overflow-wrap: anywhere;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  font-size: 11.5px;
  color: var(--c-text-3);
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
.ft-path {
  flex: 1;
  margin: 0 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.ft-path code {
  font-family: var(--font-mono);
  color: var(--c-text-2);
  user-select: text;
}
.ft-user { font-weight: 500; margin-right: 10px; }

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
